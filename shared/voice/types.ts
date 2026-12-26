// 本地录音、播放器和媒体请求共用的最小接口，便于替换不同运行环境下的文件与音频实现。
export type LocalAudio = { path: string; name: string; size: number; release: () => void };
export type AudioPlayer = { play: () => Promise<void>; dispose: () => void };
export type MediaTask<T> = { done: Promise<T>; abort: () => void };
