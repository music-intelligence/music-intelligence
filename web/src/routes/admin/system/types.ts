// What GET /api/admin/system (api/internal/server/system.go) and /admin/system/web.json return.
export interface Sample {
	at: string;
	cpu: number;
	rss: number;
	heap: number;
	goroutines: number;
	rps: number;
	p95: number;
	errors: number;
	dbInUse: number;
	sockets: number;
}
export interface ApiSystem {
	now: string;
	every: number;
	process: {
		pid: number; started: string; go: string; os: string; cpus: number; maxprocs: number; goroutines: number;
		cpu: number; cpuUser: number; cpuSystem: number; rss: number; rssPeak: number; threads: number;
		heapAlloc: number; heapSys: number; heapObjects: number; sys: number; stack: number;
		gcCount: number; gcPauseTotalMs: number; gcLastPauseMs: number; gcCPU: number; nextGC: number;
	};
	host: { name: string; load: number[] | null; memTotal: number; memAvailable: number; disks: { path: string; total: number; free: number }[] };
	db: {
		pool: { max: number; total: number; inUse: number; idle: number; acquires: number; waited: number; waitMs: number };
		pingMs: number; size: number; version: string; connections: number; active: number;
		tables: { name: string; bytes: number; rows: number }[];
	};
	jobs: { byStatus: Record<string, number>; oldestQueued: string | null; failedDay: number; lastError: string | null };
	requests: { total: number; '4xx': number; '5xx': number };
	endpoints: Endpoint[];
	chat: { sockets: number; people: number; guests: number; readers: number; discord: boolean };
	backups: Backups;
	exports: Exports;
	series: Sample[];
}
/** Database backups (deploy/backup.sh); timer is null where there is no mib-backup timer. */
export interface Backups {
	dir: string;
	keepDays: number;
	files: { name: string; bytes: number; at: string }[];
	total: number;
	timer: { next: string | null; lastRun: string | null; lastResult: string } | null;
}
/** The open data's files and their torrent (api/internal/exports); status is null before the first run. */
export interface Exports {
	enabled: boolean;
	alive: boolean;
	dir: string;
	status: ExportsStatus | null;
}
export interface ExportsStatus {
	at: string; pid: number; started: string; running: boolean; lastRun: string | null; lastMs: number; nextRun: string; error: string;
	dump: { at: string; sqlite: ExportFile; csv: ExportFile; tables: { name: string; rows: number }[] } | null;
	mode: 'on' | 'local' | 'off'; port: number; dht: boolean;
	torrents: ExportTorrent[] | null;
}
export interface ExportFile { name: string; bytes: number; sha256: string }
export interface ExportTorrent {
	version: string; at: string; infoHash: string; magnet: string; takes: number; copies: string[]; missing: string[]; files: number; bytes: number;
	replaced?: string; state: string; error?: string; peers: number; uploaded: number; port: number;
}
export interface WebProcess {
	pid: number; node: string; os: string; uptime: number; cpu: number; cpuUser: number; cpuSystem: number;
	rss: number; heapTotal: number; heapUsed: number; external: number; arrayBuffers: number;
}
export interface Endpoint {
	pattern: string;
	count: number;
	'4xx': number;
	'5xx': number;
	avgMs: number;
	p50: number;
	p95: number;
	maxMs: number;
	totalMs: number;
	last: string;
}
