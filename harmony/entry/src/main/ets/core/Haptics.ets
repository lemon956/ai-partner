import { vibrator } from '@kit.SensorServiceKit'
import { Store } from './Api'

// The system decides whether touch feedback is enabled. Feedback must never block capture.
// 统一处理触觉反馈，设备无振动能力或反馈不可用时仍能完成原来的界面操作。
export function feedback(store: Store, cancel: boolean=false): void {
  if (!canIUse('SystemCapability.Sensors.MiscDevice') || !store.enabled('haptics')) return
  try {
    const effect=cancel?vibrator.HapticFeedback.EFFECT_SHARP:vibrator.HapticFeedback.EFFECT_SOFT
    if (vibrator.isSupportEffectSync(effect)) {
      vibrator.startVibration({type:'preset',effectId:effect,count:1},{usage:'touch'}).catch(()=>{})
    } else {
      vibrator.startVibration({type:'time',duration:cancel?16:10},{usage:'touch'}).catch(()=>{})
    }
  } catch (_) { /* Some tablets have no motor. */ }
}
