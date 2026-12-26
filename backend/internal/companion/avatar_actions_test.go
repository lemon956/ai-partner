package companion

import (
	"context"
	"slices"
	"strings"
	"testing"
)

// 控制标记即使被拆在多个增量中也必须被完整识别，避免语音合成读出动作指令。
func TestAvatarActionFilter(t *testing.T) {
	for _, tc := range []struct {
		in, want string
		actions  []avatarAction
	}{
		{" \n[[act:nod, 0, 400]]\n[[act:wave,400,3000]]你好[[act:shake,3600,500]]呀！", "你好呀！", []avatarAction{{"nod", 0, 400}, {"wave", 400, 3000}}},
		{"[[act:wave,0,800]][[act:shake,500,400]][[act:wink,800,500]][[act:bow,30000,900]][[act:tilt,30000,700]]嗯", "嗯", []avatarAction{{"wave", 0, 800}, {"wink", 800, 500}, {"bow", 30000, 900}}},
		{"[[act:smile,0,400]][[act:lean,400,500]][[act:tilt,900,850]][[act:shake,2000,600]]嗨", "嗨", []avatarAction{{"smile", 0, 400}, {"lean", 400, 500}, {"tilt", 900, 850}}},
		{"[[act:run,0,600]][[act:bow,-1,500]][[act:wave,0,399]][[act:nod,0,3001]][[act:wink,30001,900]][[act:nod,x,400]]好", "好", nil},
		{"正文[[act:wave,10,600]]保留[文字] [[other]] [", "正文保留[文字] [[other]] [", nil},
		{"[[act:" + strings.Repeat("x", 300) + "]]好[[act:bad\n继续[[act:nod,0,", "好继续", nil},
	} {
		for _, size := range []int{1, 2, 7, len(tc.in)} {
			var f avatarFilter
			var got strings.Builder
			for i := 0; i < len(tc.in); i += size {
				got.WriteString(f.write(tc.in[i:min(i+size, len(tc.in))], false))
				if len(f.pending) > 96 {
					t.Fatal("unbounded prefix")
				}
			}
			got.WriteString(f.write("", true))
			if got.String() != tc.want || !slices.Equal(f.actions, tc.actions) {
				t.Fatalf("chunk=%d got %q %+v, want %q %+v", size, got.String(), f.actions, tc.want, tc.actions)
			}
		}
	}
}

func TestAvatarInstructionsOnlyForCallsWithRoom(t *testing.T) {
	for _, tc := range []struct {
		call   bool
		window int
		want   bool
	}{
		{false, 8192, false}, {true, 512, false}, {true, 8192, true},
	} {
		p := Profile{ContextWindow: tc.window, MaxOutputTokens: 200}
		app := Server{Provider: providerFunc(func(_ context.Context, _ Profile, m []ModelMessage, emit func(string) error) error {
			if strings.Contains(m[0].Content, avatarGuidance) != tc.want {
				t.Errorf("prompt %+v", tc)
			}
			return emit("普通回复")
		})}
		var result string
		err := app.streamReply(t.Context(), p, []ModelMessage{{Role: "system", Content: "角色"}}, replyMediaPlan{}, tc.call, func(d ProviderDelta) error {
			if len(d.avatarActions) > 0 {
				t.Fatal("unexpected gesture")
			}
			result += d.Text
			return nil
		})
		if err != nil || result != "普通回复" {
			t.Fatal(result, err)
		}
	}
}

func TestShotTrackAndPortraitScope(t *testing.T) {
	for _, tc := range []struct {
		scope    string
		expected []avatarAction
	}{
		{"whole", []avatarAction{{"wave", 0, 1600}, {"shot_whole", 0, 2400}, {"wink", 1700, 500}, {"nod", 2300, 600}}},
		{"bust", []avatarAction{{"wave", 0, 1600}, {"shot_near", 50, 2500}, {"wink", 1700, 500}, {"nod", 2300, 600}}},
		{"head", []avatarAction{{"wink", 1700, 500}, {"nod", 2300, 600}}},
		{"locked", []avatarAction{{"wave", 0, 1600}, {"wink", 1700, 500}, {"nod", 2300, 600}}},
		{"off", nil},
		{"untrusted", []avatarAction{{"wave", 0, 1600}, {"wink", 1700, 500}, {"nod", 2300, 600}}},
	} {
		var text strings.Builder
		filter := avatarFilter{view: avatarView(tc.scope)}
		raw := "[[act:shot_close,0,1100]][[act:shot_whole,0,15000]][[act:wave,0,1600]][[act:shot_whole,0,2400]][[act:shot_near,50,2500]][[act:wink,1700,500]][[act:nod,2300,600]]你好呀"
		for _, r := range raw {
			text.WriteString(filter.write(string(r), false))
		}
		text.WriteString(filter.write("", true))
		if !slices.Equal(filter.actions, tc.expected) || text.String() != "你好呀" {
			t.Errorf("%s %v %s", tc.scope, filter.actions, text.String())
		}
	}
	if strings.Contains(cameraGuidance("bust"), "shot_whole") || strings.Contains(cameraGuidance("locked"), "shot_") {
		t.Fatal("invalid camera prompt")
	}
}
