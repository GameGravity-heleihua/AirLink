// Package licenses 保存随 Windows 程序离线分发的第三方许可。
package licenses

import "embed"

//go:embed *.txt
var Files embed.FS
