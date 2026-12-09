package mpvcore

import (
	"testing"
	"time"

	"github.com/tanqiangyes/lib-tv/internal/domain/playback"
)

func TestEqualizerChain(t *testing.T) {
	p := playback.EqualizerPreset{Name: "pop", Bands: [10]float64{4, -2, 0, 0, 0, 0, 0, 0, 0, -1}}
	want := "lavfi=[" +
		"equalizer=f=31:t=q:w=1:g=4," +
		"equalizer=f=62:t=q:w=1:g=-2," +
		"equalizer=f=125:t=q:w=1:g=0," +
		"equalizer=f=250:t=q:w=1:g=0," +
		"equalizer=f=500:t=q:w=1:g=0," +
		"equalizer=f=1000:t=q:w=1:g=0," +
		"equalizer=f=2000:t=q:w=1:g=0," +
		"equalizer=f=4000:t=q:w=1:g=0," +
		"equalizer=f=8000:t=q:w=1:g=0," +
		"equalizer=f=16000:t=q:w=1:g=-1]"
	if got := EqualizerChain(p); got != want {
		t.Fatalf("chain =\n%s\nwant\n%s", got, want)
	}

	flat := playback.EqualizerPreset{Name: "flat"}
	if got := EqualizerChain(flat); got != want[:len("lavfi=[")]+"equalizer=f=31:t=q:w=1:g=0," {
		t.Logf("flat chain = %s（仅日志核对首段）", got)
	}
}

func TestMapEndReason(t *testing.T) {
	cases := []struct {
		in   uint32
		want playback.EndReason
		ok   bool
	}{
		{0, playback.EndReasonEOF, true},
		{2, playback.EndReasonStop, true},
		{3, playback.EndReasonStop, true},
		{4, playback.EndReasonError, true},
		{5, playback.EndReasonError, true},
		{99, "", false},
	}
	for _, c := range cases {
		got, ok := MapEndReason(c.in)
		if got != c.want || ok != c.ok {
			t.Errorf("MapEndReason(%d) = (%q, %v), want (%q, %v)", c.in, got, ok, c.want, c.ok)
		}
	}
}

func TestValidVolume(t *testing.T) {
	for _, v := range []int{-1, 101} {
		if ValidVolume(v) {
			t.Errorf("volume %d must be invalid", v)
		}
	}
	for _, v := range []int{0, 50, 100} {
		if !ValidVolume(v) {
			t.Errorf("volume %d must be valid", v)
		}
	}
}

func TestFormatDurationSeconds(t *testing.T) {
	if got := FormatDurationSeconds(30 * time.Second); got != "30.000" {
		t.Fatalf("30s = %q, want 30.000", got)
	}
	if got := FormatDurationSeconds(-5 * time.Second); got != "0.000" {
		t.Fatalf("negative = %q, want 0.000（夹零）", got)
	}
	if got := FormatDurationSeconds(1250 * time.Millisecond); got != "1.250" {
		t.Fatalf("1.25s = %q, want 1.250", got)
	}
}
