import type { ImageInput, Message } from './contracts.ts';

// A lost stream may still have committed the user's turn before its start event
// reached the browser. Read history; never resend a request to discover its state.
export async function recoverChatTurn(load: () => Promise<Message[]>, options: {
 beforeIDs: string[]; content: string; images: ImageInput[]; assistantID?: string; rejected?: boolean;
}, pause: () => Promise<void> = () => new Promise(resolve => setTimeout(resolve, 150))): Promise<{ messages: Message[]; accepted: boolean }> {
 for (let attempt = 0; ; attempt++) {
  const messages = await load();
  const userIndex = options.rejected ? -1 : messages.findIndex(message => message.role === 'user' && !options.beforeIDs.includes(message.id)
   && message.content === options.content && (message.images?.length ?? 0) === options.images.length
   && options.images.every((image, i) => message.images?.[i]?.data === image.data && message.images?.[i]?.content_type === image.content_type));
  const assistantIndex = options.assistantID ? messages.findIndex(message => message.id === options.assistantID)
   : userIndex < 0 ? -1 : messages.findIndex((message, i) => i > userIndex && message.role === 'assistant');
  const accepted = !options.rejected && (userIndex >= 0 || assistantIndex >= 0);
  if (accepted && assistantIndex >= 0 && messages[assistantIndex].status === 'streaming') {
   if (attempt < 4) { await pause(); continue; }
   // The transport has ended for this client; don't leave a listening/streaming
   // placeholder indefinitely while server cancellation catches up.
   return { accepted, messages: messages.map((message, i) => i === assistantIndex ? { ...message, status: 'interrupted' } : message) };
  }
  return { messages, accepted };
 }
}
