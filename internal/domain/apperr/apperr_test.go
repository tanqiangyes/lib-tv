package apperr

import (
	"errors"
	"testing"
)

func TestWrapPreservesChain(t *testing.T) {
	cause := errors.New("disk error")
	err := Wrap(CodeDBMigrate, MsgDBMigrate, cause, "apply 0001_init.sql")

	var ae *AppError
	if !errors.As(err, &ae) {
		t.Fatal("Wrap must return *AppError")
	}
	if ae.Code != CodeDBMigrate {
		t.Fatalf("code = %q, want E-DB-010", ae.Code)
	}
	if ae.MsgKey != MsgDBMigrate {
		t.Fatalf("msg key = %q, want %q", ae.MsgKey, MsgDBMigrate)
	}
	if ae.Error() != MsgDBMigrate {
		t.Fatalf("Error() = %q, want MsgKey（UI 层翻译）", ae.Error())
	}
	if !errors.Is(err, cause) {
		t.Fatal("Unwrap 必须保留错误链")
	}
}

func TestNewWithoutCause(t *testing.T) {
	err := New(CodeDBMigrate, MsgDBMigrate, nil)
	if err.Cause != nil {
		t.Fatalf("cause = %v, want nil", err.Cause)
	}
	if err.Error() != MsgDBMigrate {
		t.Fatalf("Error() = %q", err.Error())
	}
}
