package cmd

import (
	"os"
	"path/filepath"
	"testing"
)

func TestDiscoverInstallableSkills(t *testing.T) {
	root := t.TempDir()
	mustMkSkill := func(name string, withMD bool) {
		d := filepath.Join(root, name)
		if err := os.MkdirAll(d, 0o755); err != nil {
			t.Fatal(err)
		}
		if withMD {
			if err := os.WriteFile(filepath.Join(d, "SKILL.md"), []byte("# "+name+"\n"), 0o644); err != nil {
				t.Fatal(err)
			}
		}
	}
	mustMkSkill("xxljob-shared", true)
	mustMkSkill("xxljob-job", true)
	mustMkSkill("xxljob-empty", false)
	mustMkSkill("other-skill", true)

	names, err := discoverInstallableSkills(root, nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(names) != 2 || names[0] != "xxljob-job" || names[1] != "xxljob-shared" {
		t.Fatalf("got %v", names)
	}

	names, err = discoverInstallableSkills(root, []string{"xxljob-shared"})
	if err != nil || len(names) != 1 || names[0] != "xxljob-shared" {
		t.Fatalf("filter: %v %v", names, err)
	}

	if _, err := discoverInstallableSkills(root, []string{"xxljob-missing"}); err == nil {
		t.Fatal("expected missing skill error")
	}
}

func TestDefaultSkillsInstallDir(t *testing.T) {
	d := defaultSkillsInstallDir()
	if filepath.Base(d) != "skills" || filepath.Base(filepath.Dir(d)) != ".agents" {
		t.Fatalf("unexpected default dir %q", d)
	}
}

func TestInstallOneSkillCopyAndSkip(t *testing.T) {
	srcRoot := t.TempDir()
	dstRoot := t.TempDir()
	src := filepath.Join(srcRoot, "xxljob-shared")
	if err := os.MkdirAll(filepath.Join(src, "references"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(src, "SKILL.md"), []byte("skill\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(src, "references", "a.md"), []byte("ref\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	dst := filepath.Join(dstRoot, "xxljob-shared")

	ins, sk, err := installOneSkill(src, dst, false, false, false)
	if err != nil || sk != nil || ins == nil || ins.Mode != "copy" {
		t.Fatalf("install: ins=%v sk=%v err=%v", ins, sk, err)
	}
	if _, err := os.Stat(filepath.Join(dst, "SKILL.md")); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(dst, "references", "a.md")); err != nil {
		t.Fatal(err)
	}

	_, sk, err = installOneSkill(src, dst, false, false, false)
	if err != nil || sk == nil || sk.Reason != "exists" {
		t.Fatalf("skip: sk=%v err=%v", sk, err)
	}

	ins, sk, err = installOneSkill(src, dst, false, true, false)
	if err != nil || sk != nil || ins == nil {
		t.Fatalf("force: ins=%v sk=%v err=%v", ins, sk, err)
	}
}