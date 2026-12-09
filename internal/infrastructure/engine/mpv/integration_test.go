//go:build integration

package mpv

// 集成测试：真实 libmpv 播放链路（SPEC §9.1）。
//
// 偏差说明：go-mpv 在包 init 阶段加载 libmpv（缺失即 panic），
// 因此"无 libmpv 环境 t.Skip"不可实现；改为整体置于 integration
// 构建标签——无 libmpv 的环境不运行（不传 -tags integration 即可）。
// 运行前置：libmpv-2.dll 可被发现（本包目录/CWD/PATH 均可）。
//   go test -tags integration ./internal/infrastructure/engine/mpv/

import (
	"context"
	"testing"
	"time"

	"github.com/tanqiangyes/lib-tv/internal/domain/media"
	"github.com/tanqiangyes/lib-tv/internal/domain/playback"
)

// waitEvent 等待指定类型事件（忽略进度等其他事件），超时 Fatal。
func waitEvent(t *testing.T, e *Engine, wantType playback.EventType, timeout time.Duration) playback.RawEvent {
	t.Helper()
	deadline := time.Now().Add(timeout)
	for {
		select {
		case ev := <-e.Events():
			if ev.Type == wantType {
				return ev
			}
		default:
		}
		if time.Now().After(deadline) {
			t.Fatalf("timeout waiting for %s", wantType)
		}
		time.Sleep(20 * time.Millisecond)
	}
}

func TestEngineIntegrationPlayback(t *testing.T) {
	e := NewEngine()
	defer e.Close()
	ctx := context.Background()

	// 加载 → FileLoaded
	if err := e.Load(ctx, media.Source{URL: "testdata/sample.mp4", Kind: media.KindVideo}, 0); err != nil {
		t.Fatalf("load: %v", err)
	}
	waitEvent(t, e, playback.EventFileLoaded, 15*time.Second)

	// 音量契约
	if err := e.SetVolume(50); err != nil {
		t.Fatalf("volume 50: %v", err)
	}
	if err := e.SetVolume(150); err == nil {
		t.Fatal("volume 150 must fail")
	}

	// 播放推进：1.5s 后 Position > 0
	time.Sleep(1500 * time.Millisecond)
	pos, err := e.Position()
	if err != nil || pos <= 0 {
		t.Fatalf("position = %v (%v), want > 0", pos, err)
	}

	// Seek 到 5s 附近（样例全长 ~10s，seek 到片尾会直接触发 EOF）
	if err := e.Seek(5 * time.Second); err != nil {
		t.Fatalf("seek: %v", err)
	}
	time.Sleep(400 * time.Millisecond)
	if pos2, _ := e.Position(); pos2 < 3*time.Second || pos2 > 8*time.Second {
		t.Fatalf("position after seek = %v, want ~5s", pos2)
	}

	// 停止 → end-file(stop)
	if err := e.Stop(); err != nil {
		t.Fatalf("stop: %v", err)
	}
	waitEvent(t, e, playback.EventEndFile, 5*time.Second)
}

func TestEngineIntegrationEqualizer(t *testing.T) {
	e := NewEngine()
	defer e.Close()
	ctx := context.Background()

	if err := e.Load(ctx, media.Source{URL: "testdata/sample.mp4", Kind: media.KindVideo}, 0); err != nil {
		t.Fatalf("load: %v", err)
	}
	waitEvent(t, e, playback.EventFileLoaded, 15*time.Second)

	// 合法预设：af 滤镜链写入成功（purego 模式属性写入验证，SPEC §11.1-2）
	preset := playback.EqualizerPreset{Name: "bass", Bands: [10]float64{8, 4, 0, 0, 0, 0, 0, 0, 0, 0}}
	if err := e.SetEqualizer(preset); err != nil {
		t.Fatalf("set equalizer: %v", err)
	}
	if err := e.ClearEqualizer(); err != nil {
		t.Fatalf("clear equalizer: %v", err)
	}

	// 非法增益：域校验拦截，不触达引擎
	bad := playback.EqualizerPreset{Name: "bad", Bands: [10]float64{13, 0, 0, 0, 0, 0, 0, 0, 0, 0}}
	if err := e.SetEqualizer(bad); err == nil {
		t.Fatal("非法增益必须报错")
	}
}
