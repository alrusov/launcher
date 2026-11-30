package launcher

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"testing"
)

//----------------------------------------------------------------------------------------------------------------------------//

func writeFile(t *testing.T, dir string, name string, data string) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(dir, name), []byte(data), 0o644); err != nil {
		t.Fatal(err)
	}
}

func unsetEnv(t *testing.T, names ...string) {
	t.Helper()
	for _, name := range names {
		t.Setenv(name, "") // registers the restore
		os.Unsetenv(name)
	}
}

//----------------------------------------------------------------------------------------------------------------------------//

func TestExpandEnvName(t *testing.T) {
	unsetEnv(t, "TL_UNSET")
	t.Setenv("TL_SET", "yes")
	t.Setenv("TL_EMPTY", "")

	cases := map[string]string{
		".env":                        ".env",
		"x-${TL_SET}":                 "x-yes",
		"x-${TL_SET-no}":              "x-yes",
		"x-${TL_UNSET-no}":            "x-no",
		"x-${TL_UNSET}":               "x-",
		"x-${TL_EMPTY-no}":            "x-",
		"x-${TL_EMPTY:-no}":           "x-no",
		"x-${TL_UNSET:-no}-${TL_SET}": "x-no-yes",
	}

	for src, exp := range cases {
		if v := expandEnvName(src); v != exp {
			t.Errorf("%q: got %q, expected %q", src, v, exp)
		}
	}
}

//----------------------------------------------------------------------------------------------------------------------------//

// TestLoadEnvFilesChain -- the default chain: .env wins over .env-local wins over the layer wins over the template
func TestLoadEnvFilesChain(t *testing.T) {
	names := []string{"MULTIHOST", "TL_A", "TL_B", "TL_C", "TL_D", "TL_LAYER"}

	for _, multi := range []string{"", "false", "true"} {
		t.Run("MULTIHOST="+multi, func(t *testing.T) {
			dir := t.TempDir()
			t.Chdir(dir)
			unsetEnv(t, names...)

			env := "TL_A=env\n"
			if multi != "" {
				env += "MULTIHOST=" + multi + "\n"
			}
			writeFile(t, dir, ".env", env)
			writeFile(t, dir, ".env-local", "TL_A=local\nTL_B=local\n")
			writeFile(t, dir, ".env-template-multihost-true", "TL_C=${TL_C-multi}\nTL_LAYER=${TL_LAYER-true}\n")
			// .env-template-multihost-false is absent -- must be skipped silently
			writeFile(t, dir, ".env-template", "TL_A=${TL_A-tmpl}\nTL_B=${TL_B-tmpl}\nTL_C=${TL_C-single}\nTL_D=${TL_D-tmpl}\nTL_LAYER=${TL_LAYER-}\n")

			if err := loadEnvFiles(DefaultEnvFiles, false); err != nil {
				t.Fatal(err)
			}

			expC, expLayer := "single", ""
			if multi == "true" {
				expC, expLayer = "multi", "true"
			}

			// .env-local is a service override, so it wins over .env (the later plain assignment)
			exp := map[string]string{"TL_A": "local", "TL_B": "local", "TL_C": expC, "TL_D": "tmpl", "TL_LAYER": expLayer}
			for name, e := range exp {
				if v := os.Getenv(name); v != e {
					t.Errorf("%s: got %q, expected %q", name, v, e)
				}
			}
		})
	}
}

//----------------------------------------------------------------------------------------------------------------------------//

func TestLoadEnvFilesErrors(t *testing.T) {
	dir := t.TempDir()
	t.Chdir(dir)
	unsetEnv(t, "TL_OK")

	writeFile(t, dir, "ok.env", "TL_OK=1\n")
	writeFile(t, dir, "bad.env", "=1\n")

	// not strict: missing and broken files do not stop the chain
	if err := loadEnvFiles([]string{"missing.env", "bad.env", "ok.env"}, false); err != nil {
		t.Errorf("not strict: %v", err)
	}
	if os.Getenv("TL_OK") != "1" {
		t.Errorf("not strict: ok.env not loaded")
	}

	// strict: a missing file is an error
	if err := loadEnvFiles([]string{"ok.env", "missing.env"}, true); !errors.Is(err, fs.ErrNotExist) {
		t.Errorf("strict missing: got %v", err)
	}

	// strict: a broken file is an error
	if err := loadEnvFiles([]string{"bad.env"}, true); err == nil {
		t.Errorf("strict bad: no error")
	}

	if os.Geteuid() == 0 {
		t.Log("running as root, permission check skipped")
		return
	}

	writeFile(t, dir, "locked.env", "TL_OK=2\n")
	if err := os.Chmod(filepath.Join(dir, "locked.env"), 0); err != nil {
		t.Fatal(err)
	}

	if err := loadEnvFiles([]string{"locked.env"}, false); err != nil {
		t.Errorf("not strict locked: %v", err)
	}
	if err := loadEnvFiles([]string{"locked.env"}, true); !errors.Is(err, fs.ErrPermission) {
		t.Errorf("strict locked: got %v", err)
	}
}

//----------------------------------------------------------------------------------------------------------------------------//
