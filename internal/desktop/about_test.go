package desktop

import (
	"airlink/licenses"
	"os"
	"strings"
	"testing"
)

func TestAboutVersionsAndLicenses(t *testing.T) {
	for file, want := range map[string]string{
		"../session/app.html":              "v" + MobileVersion,
		"../../tools/player.rc":            `"ProductVersion", "` + Version + `\0"`,
		"../../tools/airlink.rc":           `"ProductVersion", "` + Version + `\0"`,
		"../../mobile/AndroidManifest.xml": `android:versionName="` + MobileVersion + `"`,
	} {
		data, e := os.ReadFile(file)
		if e != nil || !strings.Contains(string(data), want) {
			t.Fatalf("版本不一致 %s %s %v", file, want, e)
		}
	}
	for _, c := range credits {
		full, e := licenses.Files.ReadFile(c.file)
		if e != nil || len(full) < 500 || c.name == "" || c.author == "" || c.license == "" {
			t.Errorf("署名或许可不完整 %s %v", c.name, e)
		}
	}
}
