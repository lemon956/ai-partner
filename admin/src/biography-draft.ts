import type {BiographyContent,CompanionBiography} from '../../shared/biography.ts';

export type BiographyDraft=Pick<CompanionBiography,'id'|'title'|'content'>&{original?:CompanionBiography};
// 整理表单中的可选字段、关系与时间线，避免空白输入造成无效变更。
export function cleanBiographyContent(c:BiographyContent):BiographyContent{return {...c,...Object.fromEntries((['traits','values','interests','habits','goals'] as const).map(key=>[key,c[key].map(v=>v.trim()).filter(Boolean)]))};}
export function hasBiographyEdits(draft:BiographyDraft|undefined,saved:CompanionBiography|undefined):boolean{
 if(!draft)return false;
 return !saved||draft.title.trim()!==saved.title||JSON.stringify(cleanBiographyContent(draft.content))!==JSON.stringify(saved.content);
}
export function biographyDraftID():string{
 // getRandomValues also works on a LAN HTTP admin page; randomUUID requires HTTPS.
 return 'bio-'+Array.from(crypto.getRandomValues(new Uint8Array(16)),v=>v.toString(16).padStart(2,'0')).join('');
}
