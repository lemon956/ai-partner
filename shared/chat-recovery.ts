import type { ImageInput, Message } from './contracts.ts';

// 客户端没有收到开始事件时服务端可能已落库。通过重读历史判断接收状态，避免重发触发第二次操作。
// A lost stream may still have committed the user's turn before its start event
// reached the browser. Read history; never resend a request to discover its state.
export async function recoverChatTurn(load: () => Promise<Message[]>, options: {
 beforeIDs: string[]; content: string; images: ImageInput[]; assistantID?: string; rejected?: boolean;
}, pause: () => Promise<void> = () => new Promise(resolve => setTimeout(resolve, 150))): Promise<{ messages: Message[]; accepted: boolean }> {
 for (let attempt = 0; ; attempt++) {
  const messages = await load();
  // 只检查本轮开始前不存在的消息，同时比对文字和图片，避免把之前发过的相同内容当成新回执。
  const userIndex = options.rejected ? -1 : messages.findIndex(message => message.role === 'user' && !options.beforeIDs.includes(message.id)
   && message.content === options.content && (message.images?.length ?? 0) === options.images.length
   && options.images.every((image, i) => message.images?.[i]?.data === image.data && message.images?.[i]?.content_type === image.content_type));
  const assistantIndex = options.assistantID ? messages.findIndex(message => message.id === options.assistantID)
   : userIndex < 0 ? -1 : messages.findIndex((message, i) => i > userIndex && message.role === 'assistant');
  const accepted = !options.rejected && (userIndex >= 0 || assistantIndex >= 0);
  // 对尚在写入的助手消息做有限等待，超出等待范围后停止在本机显示持续生成状态。
  if (accepted && assistantIndex >= 0 && messages[assistantIndex].status === 'streaming') {
   if (attempt < 4) { await pause(); continue; }
   // The transport has ended for this client; don't leave a listening/streaming
   // placeholder indefinitely while server cancellation catches up.
   return { accepted, messages: messages.map((message, i) => i === assistantIndex ? { ...message, status: 'interrupted' } : message) };
  }
  return { messages, accepted };
 }
}
