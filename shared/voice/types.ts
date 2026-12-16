export type LocalAudio = { path: string; name: string; size: number; release: () => void };
export type AudioPlayer = { play: () => Promise<void>; dispose: () => void };
export type MediaTask<T> = { done: Promise<T>; abort: () => void };
