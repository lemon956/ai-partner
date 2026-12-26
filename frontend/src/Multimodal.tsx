import { useEffect, useRef, useState } from 'react';
import { ImagePlus, LoaderCircle, Mic, Square, Upload, Volume2, X } from 'lucide-react';
import { synthesizeAudio, transcribeAudio, type ImageInput } from './api';
import { recordingWAV } from '../../shared/voice/browser.ts';
import { currentBrowserRecordingBlockReason } from '../../shared/voice/recording-policy.ts';

export const stopAudio = () => window.dispatchEvent(new Event('partner:stop-audio'));
export const imageURL = (image: ImageInput) => `data:${image.content_type};base64,${image.data}`;

// 选择图片后先校验并准备预览数据，发送时复用同一份内容，避免预览与实际提交不一致。
export function ImagePicker({ images, changed, disabled, error, busyChanged }: {
 images: ImageInput[]; changed: (images: ImageInput[]) => void; disabled: boolean; error: (text: string) => void; busyChanged: (busy: boolean) => void;
}) {
 const input = useRef<HTMLInputElement>(null);
 const [busy, setBusy] = useState(false);
 const mounted = useRef(true);
 useEffect(() => { mounted.current = true; return () => { mounted.current = false; busyChanged(false); }; }, []);
 return <><input ref={input} type="file" accept="image/png,image/jpeg" multiple hidden aria-label="选择图片" onChange={async event => {
  const files = Array.from(event.target.files ?? []); event.target.value = '';
  if (files.length + images.length > 4) { error('每轮最多添加 4 张图片。'); return; }
  setBusy(true); busyChanged(true); error('');
  try {
   const additions = await Promise.all(files.map(file => new Promise<ImageInput>((resolve, reject) => {
    if (!['image/png', 'image/jpeg'].includes(file.type) || file.size > 2 * 1024 * 1024) { reject(new Error('请使用单张不超过 2 MiB 的 PNG 或 JPEG 图片。')); return; }
    const reader = new FileReader();
    reader.onerror = () => reject(new Error('图片读取失败。'));
    reader.onload = () => resolve({ name: file.name.slice(0, 120), content_type: file.type, data: String(reader.result).split(',')[1] });
    reader.readAsDataURL(file);
   })));
   if (mounted.current) changed([...images, ...additions]);
  } catch (e) { error((e as Error).message); }
  finally { if (mounted.current) { setBusy(false); busyChanged(false); } }
 }} /><button className="icon-button" disabled={disabled || busy || images.length >= 4} aria-label="添加图片" title="添加 PNG / JPEG，最多 4 张，每张 2 MiB" onClick={() => input.current?.click()}>{busy ? <LoaderCircle size={19} className="spin" /> : <ImagePlus size={19} />}</button></>;
}

export function ImagePreviews({ images, remove }: { images: ImageInput[]; remove?: (index: number) => void }) {
 const [selected, setSelected] = useState<ImageInput | null>(null);
 const dialog = useRef<HTMLDialogElement>(null);
 useEffect(() => { if (selected) dialog.current?.showModal(); else dialog.current?.close(); }, [selected]);
 return <><div className="image-previews">{images.map((image, index) => <figure key={index}><button className="image-open" aria-label={`查看图片：${image.name || index + 1}`} onClick={() => setSelected(image)}><img src={imageURL(image)} alt={image.name || `图片 ${index + 1}`} /></button>{remove && <button className="icon-button image-remove" aria-label={`移除图片 ${index + 1}`} onClick={() => remove(index)}><X size={14} /></button>}</figure>)}</div>
 <dialog className="image-dialog" ref={dialog} aria-label="图片预览" onCancel={event => { event.preventDefault(); setSelected(null); }} onClick={event => { if (event.target === dialog.current) setSelected(null); }}><button className="icon-button" aria-label="关闭图片预览" onClick={() => setSelected(null)}><X size={20} /></button>{selected && <img src={imageURL(selected)} alt={selected.name || '图片'} />}</dialog></>;
}

// 处理输入框中的短录音。根据当前识别服务的要求选择可用录音格式，独立于实时电话会话。
export function VoiceInput({ disabled, transcript, error, busyChanged, wavRequired = false }: {
 disabled: boolean; transcript: (text: string) => void; error: (message: string) => void; busyChanged: (busy: boolean) => void; wavRequired?: boolean;
}) {
 const [recording, setRecording] = useState(false);
 const [recognizing, setRecognizing] = useState(false);
 const [requesting, setRequesting] = useState(false);
 const recorder = useRef<MediaRecorder | null>(null);
 const stream = useRef<MediaStream | null>(null);
 const controller = useRef<AbortController | null>(null);
 const mounted = useRef(true);
 const timer = useRef<ReturnType<typeof setTimeout> | undefined>(undefined);
 const upload = useRef<HTMLInputElement>(null);
 const recordingRestriction = currentBrowserRecordingBlockReason();
 const recognize = async (audio: Blob, convert = false) => {
  setRecognizing(true); busyChanged(true); error(''); stopAudio();
  const abort = new AbortController(); controller.current = abort;
  try {
   if (convert) audio = await recordingWAV(audio);
   if (abort.signal.aborted) return;
   const text = await transcribeAudio(audio, abort.signal);
   if (mounted.current && !abort.signal.aborted) transcript(text);
  } catch (e) { if (mounted.current && (e as Error).name !== 'AbortError') error((e as Error).message); }
  finally { if (mounted.current) { setRecognizing(false); busyChanged(false); } }
 };
 useEffect(() => {
  mounted.current = true;
  return () => {
   mounted.current = false; clearTimeout(timer.current); controller.current?.abort();
   if (recorder.current && recorder.current.state !== 'inactive') recorder.current.stop();
   stream.current?.getTracks().forEach(track => track.stop()); busyChanged(false);
  };
 }, []);
 const start = async () => {
  const restriction = currentBrowserRecordingBlockReason();
  if (restriction) { error(restriction); return; }
  if (!navigator.mediaDevices?.getUserMedia || typeof MediaRecorder === 'undefined') { error('当前浏览器不支持麦克风录音，请更新浏览器或上传已有录音。'); return; }
  setRequesting(true); busyChanged(true); error(''); stopAudio();
  try {
   const media = await navigator.mediaDevices.getUserMedia({ audio: true });
   if (!mounted.current) { media.getTracks().forEach(track => track.stop()); return; }
   stream.current = media;
   const mimeType = ['audio/webm;codecs=opus', 'audio/mp4', 'audio/ogg;codecs=opus'].find(type => MediaRecorder.isTypeSupported(type));
   const value = new MediaRecorder(media, { ...(mimeType ? { mimeType } : {}), audioBitsPerSecond: 64000 });
   const chunks: Blob[] = []; recorder.current = value;
   value.ondataavailable = event => { if (event.data.size) chunks.push(event.data); };
   value.onstop = () => {
    clearTimeout(timer.current); media.getTracks().forEach(track => track.stop());
    if (!mounted.current) return;
    setRecording(false);
    const audio = new Blob(chunks, { type: value.mimeType });
    if (audio.size) void recognize(audio, wavRequired); else { error('没有采集到录音。'); busyChanged(false); }
   };
   value.onerror = () => { error('录音未完成，请重试或上传录音文件。'); if (value.state !== 'inactive') value.stop(); };
   value.start(); setRecording(true);
   timer.current = setTimeout(() => { if (value.state !== 'inactive') value.stop(); }, 120000);
  } catch { stream.current?.getTracks().forEach(track => track.stop()); error('未能打开麦克风，请检查浏览器权限，或上传录音文件。'); busyChanged(false); }
  finally { if (mounted.current) setRequesting(false); }
 };
 return <><input ref={upload} hidden type="file" accept="audio/*" aria-label="选择录音" onChange={event => { const file = event.target.files?.[0]; event.target.value = ''; if (file) { if (file.size > 20 * 1024 * 1024) error('录音不能超过 20 MiB。'); else void recognize(file); } }} />
  <button className={`icon-button ${recording ? 'recording' : ''}`} disabled={disabled || recognizing || requesting || !!recordingRestriction} aria-label={recording ? '结束录音并转写' : '开始录音'} title={recordingRestriction || (recording ? '结束并转写（单次最长 2 分钟）' : disabled ? '请先配置语音识别模型' : '录音，转写后可编辑再发送')} onClick={() => recording ? recorder.current?.stop() : void start()}>{recognizing || requesting ? <LoaderCircle className="spin" size={19} /> : recording ? <Square size={18} fill="currentColor" /> : <Mic size={19} />}</button>
  <button className="icon-button" disabled={disabled || recording || recognizing || requesting} aria-label="上传录音转写" title="上传录音转写" onClick={() => upload.current?.click()}><Upload size={18} /></button>
  {(recording || recognizing) && <span className="voice-state" role="status">{recording ? '录音中' : '转写中'}</span>}</>;
}

// 对现有文字主动发起朗读，和直接播放模型已返回的语音附件分开处理。
export function SpeechButton({ text, error, conversationId = '' }: { text: string; error: (message: string) => void; conversationId?: string }) {
 const [playing, setPlaying] = useState(false);
 const [busy, setBusy] = useState(false);
 const audio = useRef<HTMLAudioElement | null>(null);
 const controller = useRef<AbortController | null>(null);
 const url = useRef('');
 const stop = () => { controller.current?.abort(); audio.current?.pause(); audio.current = null; if (url.current) URL.revokeObjectURL(url.current); url.current = ''; setPlaying(false); setBusy(false); };
 useEffect(() => { window.addEventListener('partner:stop-audio', stop); return () => { window.removeEventListener('partner:stop-audio', stop); stop(); }; }, []);
 const play = async () => {
  if (playing || busy) { stop(); return; }
  stopAudio(); const abort = new AbortController(); controller.current = abort; setBusy(true);
  try {
   const blob = await synthesizeAudio(text, abort.signal, conversationId);
   if (abort.signal.aborted) return;
   url.current = URL.createObjectURL(blob); const value = new Audio(url.current); audio.current = value;
   value.onended = stop; value.onerror = () => { stop(); error('浏览器无法播放合成音频。'); };
   setPlaying(true); await value.play();
  } catch (e) { if (!abort.signal.aborted) { stop(); error((e as Error).message); } }
  finally { if (!abort.signal.aborted) setBusy(false); }
 };
 return <button className="text-button speech-button" disabled={text.length > 4000} title={text.length > 4000 ? '单次播报最多 4000 个字符' : 'AI 合成语音'} onClick={() => void play()}>{busy ? <LoaderCircle size={14} className="spin" /> : playing ? <Square size={14} /> : <Volume2 size={14} />}{playing || busy ? '停止播报' : '语音播报'}</button>;
}
