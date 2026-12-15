// SPDX-License-Identifier: MIT
package error

import (
	"bytes"
	"os"
	"os/exec"
	"strings"
	"testing"

	i18n "yoshinon/i18n"
)

func TestFprint(t *testing.T) {
	var buf bytes.Buffer
	Fprint(&buf, "something failed")
	out := buf.String()
	for _, want := range []string{"something failed", "  .^.   .^.", "report at:", "https://github.com/Moe-hacker/yoshinon/issues"} {
		if !strings.Contains(out, want) {
			t.Errorf("output does not contain %q:\n%s", want, out)
		}
	}
}

func TestFprintTranslatedFooter(t *testing.T) {
	if err := i18n.Init(i18n.Options{Lang: "ru"}); err != nil {
		t.Fatal(err)
	}
	defer i18n.Init(i18n.Options{Disable: true})
	var buf bytes.Buffer
	Fprint(&buf, "ошибка")
	if !strings.Contains(buf.String(), "сообщите здесь") {
		t.Errorf("footer was not translated: %s", buf.String())
	}
}

func TestErrorExitsWithOne(t *testing.T) {
	if os.Getenv("YOSHINON_ERROR_HELPER") == "1" {
		Error("helper boom")
		return
	}
	cmd := exec.Command(os.Args[0], "-test.run=TestErrorExitsWithOne")
	cmd.Env = append(os.Environ(), "YOSHINON_ERROR_HELPER=1")
	out, err := cmd.CombinedOutput()
	if exitErr, ok := err.(*exec.ExitError); !ok || exitErr.ExitCode() != 1 {
		t.Fatalf("expected exit code 1, got %v (%s)", err, out)
	}
	if !strings.Contains(string(out), "helper boom") {
		t.Errorf("helper output missing error: %s", out)
	}
}
