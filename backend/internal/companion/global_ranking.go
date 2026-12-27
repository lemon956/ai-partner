package companion

import (
	"context"
	"sync"
)

// Per-call affinity expires with the voice session. Never retain conversation
// IDs or raw text in the shared health counters.
type voiceRouteKey struct{}

// 把本次通话选中的路由信息随上下文传递，避免不同会话共享可变的选择状态。
func withVoiceRoutes(ctx context.Context) context.Context {
	return context.WithValue(ctx, voiceRouteKey{}, &sync.Map{})
}

func (plan *routePlan) memberKey(m routeMember) string {
	if plan.global == nil {
		return plan.key() + "/" + m.Member
	}
	v := m.profile
	return globalRouterID + "/" + v.EndpointID + "/" + m.Member + "/" + m.Operation + "/" + v.resolvedOperation.Invocation + "/" + v.Model
}
