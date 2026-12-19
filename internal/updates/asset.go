package updates

import (
	"encoding/hex"
	"os"
	"regexp"
	"strings"
)

type asset struct {
	Name   string
	Size   int64
	Digest string
	URL    string `json:"browser_download_url"`
}

// Match the Giode release workflow. Never guess from an arbitrary executable.
func chooseAsset(assets []asset, tag, platform, arch string) *asset {
	if !regexp.MustCompile(`^v?[0-9]+(\.[0-9]+){2,3}$`).MatchString(tag) {
		return nil
	}
	version := regexp.QuoteMeta(normalize(tag))
	var pattern string
	switch platform {
	case "windows":
		pattern = "middleman-" + version + "-" + arch + "-setup[.]exe"
	case "darwin":
		pattern = "middleman-" + version + "-(" + arch + "|universal)[.]dmg"
	case "linux":
		if fileExists("/etc/debian_version") {
			pattern = "middleman_" + version + "-[0-9]+_" + arch + "[.]deb"
		} else if fileExists("/etc/redhat-release") || fileExists("/etc/SUSE-brand") || fileExists("/etc/zypp") {
			rpmArch := map[string]string{"amd64": "x86_64", "arm64": "aarch64"}[arch]
			if rpmArch == "" {
				return nil
			}
			pattern = "middleman-" + version + "-[0-9]+[.]" + rpmArch + "[.]rpm"
		} else {
			return nil
		}
	default:
		return nil
	}
	match := regexp.MustCompile("(?i)^" + pattern + "$")
	for _, a := range assets {
		digest, err := hex.DecodeString(strings.TrimPrefix(a.Digest, "sha256:"))
		if !strings.HasPrefix(a.Digest, "sha256:") || err != nil || len(digest) != 32 || a.Size <= 0 || a.Size > 512<<20 {
			continue
		}
		if match.MatchString(a.Name) && a.URL == "https://github.com/xmhrnx/middlelan/releases/download/"+tag+"/"+a.Name {
			return &a
		}
	}
	return nil
}

func fileExists(path string) bool { _, err := os.Stat(path); return err == nil }
