#!/usr/bin/env python3
"""Make the setup check's compression clips (web/static/setup-check/).

Three short pieces written here as MIDI, rendered with FluidSynth and the free
GeneralUser GS soundfont (the one U1 and score-to-music use), so Music Intelligence owns the
music outright. Each clip is saved three times, all as FLAC so the browser
decodes them the same way:

  <name>-ref.flac   the lossless render
  <name>-32k.flac   the same render after a 32 kbps MP3 (the easy level: LAME
                    also cuts the treble at this rate, so it sounds muffled)
  <name>-64k.flac   after a 64 kbps MP3 (the hard level)

Both MP3s are LAME, CBR, joint stereo, decoded back to 44.1 kHz.

The pieces lean on what MP3 at a low bitrate smears first: cymbals, hi-hats,
shakers, harpsichord and bright attacks.

  python3 cli/remote/setup_check_clips.py [--soundfont path] [--out dir]
"""

import argparse
import array
import os
import struct
import subprocess
import sys
import tempfile

SR = 44100
SECONDS = 6.0
TPQ = 480  # ticks per quarter note


def vlq(n: int) -> bytes:
    out = [n & 0x7F]
    n >>= 7
    while n:
        out.append(0x80 | (n & 0x7F))
        n >>= 7
    return bytes(reversed(out))


def write_midi(path: str, bpm: int, tracks: list[tuple[int, int, list[tuple[float, float, int, int]]]]) -> None:
    """tracks: (channel, program, [(start_beat, length_beats, note, velocity)])."""
    chunks = []
    tempo = 60_000_000 // bpm
    meta = b"\x00\xff\x51\x03" + tempo.to_bytes(3, "big") + b"\x00\xff\x2f\x00"
    chunks.append(meta)
    for ch, program, notes in tracks:
        events = []
        for start, length, note, vel in notes:
            on = round(start * TPQ)
            off = round((start + length) * TPQ)
            events.append((on, 1, bytes([0x90 | ch, note, vel])))
            events.append((off, 0, bytes([0x80 | ch, note, 0])))
        events.sort(key=lambda e: (e[0], e[1]))
        data = bytearray()
        if ch != 9:
            data += b"\x00" + bytes([0xC0 | ch, program])
        data += b"\x00" + bytes([0xB0 | ch, 91, 40])  # a little reverb
        t = 0
        for at, _, msg in events:
            data += vlq(at - t) + msg
            t = at
        data += b"\x00\xff\x2f\x00"
        chunks.append(bytes(data))
    with open(path, "wb") as f:
        f.write(b"MThd" + struct.pack(">IHHH", 6, 1, len(chunks), TPQ))
        for c in chunks:
            f.write(b"MTrk" + struct.pack(">I", len(c)) + c)


def groove() -> tuple[int, list]:
    """Pop-rock groove: open and closed hats, crash, snare, kick, piano chords, bass."""
    drums, piano, bass = [], [], []
    for bar in range(4):
        b = bar * 4
        for i in range(8):
            drums.append((b + i / 2, 0.25, 46 if i == 7 else 42, 92 if i % 2 == 0 else 70))
        drums += [(b, 0.5, 36, 110), (b + 1.5, 0.5, 36, 95), (b + 2, 0.5, 36, 105), (b + 1, 0.5, 38, 112), (b + 3, 0.5, 38, 112)]
        if bar in (0, 2):
            drums.append((b, 2, 49, 105))
        root = [57, 53, 48, 55][bar]
        for beat in (0, 1.5, 2.5):
            for n in (root + 12, root + 16 if bar in (1, 2) else root + 15, root + 19):
                piano.append((b + beat, 0.9, n, 84))
        bass += [(b, 1.4, root - 24, 100), (b + 1.5, 1, root - 24, 90), (b + 2.5, 1.4, root - 12, 95)]
    return 120, [(9, 0, drums), (0, 0, piano), (1, 33, bass)]


def baroque() -> tuple[int, list]:
    """Harpsichord figures over strings, with a tambourine."""
    harp, strings, tamb = [], [], []
    prog = [[60, 64, 67, 72], [57, 60, 64, 69], [53, 57, 60, 65], [55, 59, 62, 67]]
    for bar, chord in enumerate(prog):
        b = bar * 4
        figure = chord + chord[::-1]
        for i in range(16):
            harp.append((b + i / 4, 0.24, figure[i % 8] + 12, 100))
        for n in chord[:3]:
            strings.append((b, 3.95, n - 12, 70))
        for i in range(8):
            tamb.append((b + i / 2, 0.2, 54, 80 if i % 2 else 60))
    return 100, [(0, 6, harp), (1, 48, strings), (9, 0, tamb)]


def acoustic() -> tuple[int, list]:
    """Strummed steel-string guitar, shaker, ride cymbal and claps."""
    guitar, perc = [], []
    chords = [[40, 47, 52, 56, 59, 64], [45, 52, 57, 61, 64, 69], [42, 49, 54, 57, 61, 66], [47, 54, 59, 63, 66, 71]]
    for bar, chord in enumerate(chords):
        b = bar * 4
        for k, beat in enumerate((0, 1, 1.5, 2.5, 3, 3.5)):
            notes = chord if k % 2 == 0 else chord[::-1]
            for j, n in enumerate(notes):
                guitar.append((b + beat + j * 0.012, 0.8, n, 92 - j * 3))
        for i in range(16):
            perc.append((b + i / 4, 0.1, 82, 85 if i % 4 == 0 else 60))  # shaker
        for i in range(4):
            perc.append((b + i, 0.5, 51, 80))  # ride
        perc += [(b + 1, 0.2, 39, 100), (b + 3, 0.2, 39, 100)]  # claps
    return 96, [(0, 25, guitar), (9, 0, perc)]


def run(cmd: list[str]) -> None:
    subprocess.run(cmd, check=True, stdout=subprocess.DEVNULL, stderr=subprocess.PIPE)


def rms_db(path: str) -> float:
    """Overall RMS level in dBFS (ffmpeg astats)."""
    out = subprocess.run(["ffmpeg", "-hide_banner", "-nostats", "-i", path, "-af",
                          "astats=measure_perchannel=none", "-f", "null", "-"], capture_output=True, text=True).stderr
    return float([l for l in out.splitlines() if "RMS level dB" in l][-1].split(":")[-1])


def pcm(path: str, rate: int, lowpass: int | None = None) -> array.array:
    """Mono 16-bit samples at `rate`, optionally low-passed."""
    af = ["-af", f"lowpass=f={lowpass}"] if lowpass else []
    raw = subprocess.run(["ffmpeg", "-v", "error", "-i", path, *af, "-ac", "1", "-ar", str(rate), "-f", "s16le", "-"],
                         capture_output=True, check=True).stdout
    a = array.array("h")
    a.frombytes(raw)
    return a


def best_lag(ref: array.array, x: array.array, lags: range, step: int = 1) -> int:
    """The lag of x behind ref with the highest cross-correlation."""
    n = min(len(ref), len(x))
    def corr(lag: int) -> int:
        return sum(ref[i] * x[i + lag] for i in range(max(0, -lag), min(n, n - lag), step))
    return max(lags, key=corr)


def delay(ref_wav: str, low_wav: str) -> int:
    """How many samples (at SR) the decoded MP3 lags the original. At low bitrates
    LAME resamples, and the decoder does not remove all of that delay."""
    coarse = best_lag(pcm(ref_wav, 2000, 900), pcm(low_wav, 2000, 900), range(-400, 401), 2)
    guess = round(coarse * SR / 2000)
    # Refine on the first second at full rate.
    ref, x = pcm(ref_wav, SR)[:SR + 400], pcm(low_wav, SR)[:SR + 400]
    return best_lag(ref, x, range(guess - 40, guess + 41), 2)


def main() -> None:
    root = os.path.dirname(os.path.dirname(os.path.dirname(os.path.abspath(__file__))))
    ap = argparse.ArgumentParser()
    ap.add_argument("--soundfont", default=os.path.join(root, ".data", "soundfonts", "GeneralUser-GS-2.0.3.sf2"))
    ap.add_argument("--out", default=os.path.join(root, "web", "static", "setup-check"))
    args = ap.parse_args()
    if not os.path.exists(args.soundfont):
        sys.exit(f"SoundFont not found: {args.soundfont}")
    os.makedirs(args.out, exist_ok=True)
    with tempfile.TemporaryDirectory() as tmp:
        for name, make in (("groove", groove), ("baroque", baroque), ("acoustic", acoustic)):
            bpm, tracks = make()
            mid, raw, ref_wav = (os.path.join(tmp, f"{name}.{x}") for x in ("mid", "raw.wav", "ref.wav"))
            write_midi(mid, bpm, tracks)
            run(["fluidsynth", "-ni", "-g", "0.6", "-r", str(SR), "-F", raw, args.soundfont, mid])
            # Skip the first 0.2 s, keep SECONDS with short fades, at a moderate loudness.
            run(["ffmpeg", "-y", "-i", raw, "-af",
                 f"atrim=0.2:{0.2 + SECONDS},asetpts=N/SR/TB,afade=t=in:d=0.05,afade=t=out:st={SECONDS - 0.3}:d=0.3,"
                 "loudnorm=I=-20:TP=-3:LRA=11:linear=true",
                 "-ar", str(SR), "-ac", "2", "-c:a", "pcm_s16le", ref_wav])
            ref = os.path.join(args.out, f"{name}-ref.flac")
            run(["ffmpeg", "-y", "-i", ref_wav, "-c:a", "flac", "-compression_level", "12", ref])
            for kbps in (32, 64):
                mp3 = os.path.join(tmp, f"{name}.{kbps}k.mp3")
                run(["lame", "--silent", "-b", str(kbps), "--cbr", "-m", "j", ref_wav, mp3])
                # The decoder drops LAME's padding (gapless info); trim to the same length.
                # It comes out slightly quieter (the top end is gone): match its level to the
                # original, so loudness never tells the two apart.
                dec_wav = os.path.join(tmp, f"{name}.{kbps}k.dec.wav")
                run(["ffmpeg", "-y", "-i", mp3, "-ar", str(SR), "-ac", "2", "-c:a", "pcm_f32le", dec_wav])
                # Line it up with the original to the sample, so switching A and B never jumps.
                lag = delay(ref_wav, dec_wav)
                low_wav = os.path.join(tmp, f"{name}.{kbps}k.wav")
                pre = f"atrim=start_sample={lag},asetpts=N/SR/TB," if lag > 0 else (f"adelay={-lag}S:all=1," if lag < 0 else "")
                run(["ffmpeg", "-y", "-i", dec_wav, "-af", f"{pre}atrim=0:{SECONDS},apad=whole_dur={SECONDS}",
                     "-ar", str(SR), "-ac", "2", "-c:a", "pcm_f32le", low_wav])
                gain = rms_db(ref_wav) - rms_db(low_wav)
                low = os.path.join(args.out, f"{name}-{kbps}k.flac")
                run(["ffmpeg", "-y", "-i", low_wav, "-af", f"volume={gain:.3f}dB", "-sample_fmt", "s16",
                     "-c:a", "flac", "-compression_level", "12", low])
                print(f"{name}: {low} (shifted {lag} samples, gain {gain:+.2f} dB)")


if __name__ == "__main__":
    main()
