// Package kit 将随应用分发的播放组件校验后释放到当前 Windows 用户的缓存目录。
package kit

import (
	"archive/zip"
	"bytes"
	"crypto/sha256"
	"embed"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
)

//go:embed payload/*
var resources embed.FS

func Prepare(base string) (string, error) {
	manifest, err := resources.ReadFile("payload/files.json")
	if err != nil {
		return "", errors.New("尚未生成运行组件，请先运行构建脚本")
	}
	var checksums map[string]string
	if err = json.Unmarshal(manifest, &checksums); err != nil {
		return "", err
	}
	id := sha256.Sum256(manifest)
	dir := filepath.Join(base, "AirLink", "engine", hex.EncodeToString(id[:8]))
	if err = os.MkdirAll(dir, 0700); err != nil {
		return "", err
	}
	var need bool
	for name, want := range checksums {
		if filepath.Base(name) != name || !filepath.IsLocal(name) {
			return "", errors.New("无效的组件文件名")
		}
		if !intact(filepath.Join(dir, name), want) {
			need = true
			break
		}
	}
	if !need {
		return dir, nil
	}
	data, err := resources.ReadFile("payload/runtime.zip")
	if err != nil {
		return "", err
	}
	files, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil {
		return "", err
	}
	for _, f := range files.File {
		want, ok := checksums[f.Name]
		if !ok || filepath.Base(f.Name) != f.Name || !filepath.IsLocal(f.Name) {
			return "", errors.New("运行组件清单不匹配")
		}
		if !intact(filepath.Join(dir, f.Name), want) {
			if err := install(dir, f, want); err != nil {
				return "", err
			}
		}
		delete(checksums, f.Name)
	}
	if len(checksums) != 0 {
		return "", errors.New("缺少运行组件")
	}
	return dir, nil
}

func intact(name, hash string) bool {
	f, e := os.Open(name)
	if e != nil {
		return false
	}
	defer f.Close()
	h := sha256.New()
	_, e = io.Copy(h, f)
	return e == nil && hex.EncodeToString(h.Sum(nil)) == hash
}

func install(dir string, file *zip.File, want string) error {
	src, e := file.Open()
	if e != nil {
		return e
	}
	defer src.Close()
	dst, e := os.CreateTemp(dir, "airlink-*.tmp")
	if e != nil {
		return e
	}
	defer os.Remove(dst.Name())
	h := sha256.New()
	_, e = io.Copy(io.MultiWriter(dst, h), src)
	closeErr := dst.Close()
	if e != nil {
		return e
	}
	if closeErr != nil {
		return closeErr
	}
	if hex.EncodeToString(h.Sum(nil)) != want {
		return fmt.Errorf("组件校验失败 %s", file.Name)
	}
	return os.Rename(dst.Name(), filepath.Join(dir, file.Name))
}
