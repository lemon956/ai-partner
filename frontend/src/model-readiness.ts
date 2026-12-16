import type { ModelProfile, Settings } from '../../shared/contracts.ts';

type MediaRole = 'chat' | 'vision' | 'stt' | 'tts';

export function modelFor(settings: Settings | null, role: MediaRole): ModelProfile | undefined {
 if (!settings) return undefined;
 // A present empty binding explicitly disables a capability. Legacy IDs are
 // only a fallback for settings that predate the model catalog.
 const id = settings.model_bindings?.[role]?.model_id ?? settings[`${role}_profile_id`];
 return settings.profiles.find(profile => profile.id === id);
}

export function modelReady(settings: Settings | null, role: MediaRole): boolean {
 const profile = modelFor(settings, role);
 return !!profile && profile.enabled !== false && !!profile.model && !!profile.base_url
  && (!profile.capabilities || profile.capabilities.includes(role))
  && (!['volcengine_asr', 'volcengine_tts'].includes(profile.adapter) || settings?.key_status?.[profile.id] === true);
}
