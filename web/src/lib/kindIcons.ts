// An icon and a colour for each kind of entry in the directory: the filters on top of the lists
// and the papers' rows. Colours are the benchmark areas': create, manipulate,
// understand, interact.
import type { Component } from 'svelte';
import Sparks from '~icons/iconoir/sparks';
import Split from '~icons/iconoir/git-fork';
import Notes from '~icons/iconoir/music-double-note';
import Brain from '~icons/iconoir/brain';
import Medal from '~icons/iconoir/medal';
import Fingerprint from '~icons/iconoir/fingerprint';
import Rights from '~icons/iconoir/copyright';
import Wrench from '~icons/iconoir/wrench';
import Pads from '~icons/iconoir/dots-grid-3x3';
import Dials from '~icons/iconoir/control-slider';
import Disc from '~icons/iconoir/compact-disc';
import Hand from '~icons/iconoir/drag-hand-gesture';
import Box from '~icons/iconoir/box-iso';
import Laptop from '~icons/iconoir/laptop';
import Microphone from '~icons/iconoir/microphone';
import Plug from '~icons/iconoir/ev-plug';
import Terminal from '~icons/iconoir/terminal';
import Badge from '~icons/iconoir/badge-check';
import Server from '~icons/iconoir/server';
import Network from '~icons/iconoir/network';
import Wand from '~icons/iconoir/magic-wand';
import Album from '~icons/iconoir/album';
import Message from '~icons/iconoir/message-text';
import Note from '~icons/iconoir/music-note';
import Sound from '~icons/iconoir/sound-high';
import Label from '~icons/iconoir/label';
import Star from '~icons/iconoir/star';
import type { AppType, DeviceType, ServiceKind } from '#lib/api.ts';
import type { DatasetContent } from '#lib/datasets.ts';
import type { PaperTopic } from '#lib/papers.ts';

export type Tone = 'create' | 'manipulate' | 'understand' | 'interact' | 'muted';
export type KindIcon = { icon: Component; tone: Tone };
const is = (icon: Component, tone: Tone): KindIcon => ({ icon, tone });

export const TOPIC_ICON: Record<PaperTopic, KindIcon> = {
	generation: is(Sparks, 'create'),
	separation: is(Split, 'manipulate'),
	transcription: is(Notes, 'understand'),
	understanding: is(Brain, 'understand'),
	evaluation: is(Medal, 'interact'),
	detection: is(Fingerprint, 'interact'),
	rights: is(Rights, 'create'),
	tools: is(Wrench, 'manipulate')
};
export const DEVICE_ICON: Record<DeviceType, KindIcon> = {
	instrument: is(Notes, 'create'),
	sampler: is(Pads, 'create'),
	effects: is(Dials, 'manipulate'),
	dj: is(Disc, 'manipulate'),
	controller: is(Hand, 'interact'),
	other: is(Box, 'muted')
};
export const APP_ICON: Record<Exclude<AppType, 'workflow'>, KindIcon> = {
	studio: is(Laptop, 'create'),
	voice: is(Microphone, 'create'),
	instrument: is(Plug, 'create'),
	effects: is(Dials, 'manipulate'),
	engine: is(Terminal, 'understand'),
	utility: is(Wrench, 'manipulate')
};
export const SERVICE_ICON: Partial<Record<ServiceKind, KindIcon>> = {
	official: is(Badge, 'manipulate'),
	platform: is(Server, 'understand'),
	aggregator: is(Network, 'interact'),
	app: is(Wand, 'create')
};
export const CONTENT_ICON: Record<DatasetContent, KindIcon> = {
	recordings: is(Album, 'create'),
	stems: is(Split, 'manipulate'),
	'audio-text': is(Message, 'understand'),
	'audio-notes': is(Notes, 'understand'),
	notes: is(Note, 'understand'),
	sounds: is(Sound, 'create'),
	tags: is(Label, 'interact'),
	ratings: is(Star, 'interact')
};
