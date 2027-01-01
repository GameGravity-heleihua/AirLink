// 复用 MyGo 窗口图标，生成 Windows 程序资源。
package main

import (
	"airlink/internal/brand"
	"airlink/internal/desktop"
	"encoding/binary"
	"fmt"
	"os"
)

func main() {
	// 桌面图标、SDL 图标和播放器标题使用首页同一个矢量图形。
	if err := os.MkdirAll(".tools/client", 0700); err != nil {
		panic(err)
	}
	write(".tools/client/AirLink.png", desktop.LogoSize(256))
	write(".tools/client/airlink-brand.h", []byte(fmt.Sprintf(`// 由 tools/icon 根据 internal/brand 生成。
#define AIRLINK_NAME L%q
#define AIRLINK_SUBTITLE L%q
#define AIRLINK_WORDMARK_FONT L%q
#define AIRLINK_TEXT_FONT L%q
#define AIRLINK_MARK_PX %d
#define AIRLINK_WORDMARK_PX %d
`, brand.Name, brand.Subtitle, brand.WordmarkFont, brand.TextFont, brand.MarkSize, brand.WordmarkSize)))
	sizes := []int{16, 20, 24, 30, 32, 36, 42, 48, 60, 64, 72, 96, 128, 256}
	table := make([]byte, 6+16*len(sizes))
	binary.LittleEndian.PutUint16(table[2:], 1)
	binary.LittleEndian.PutUint16(table[4:], uint16(len(sizes)))
	var images []byte
	for i, size := range sizes {
		b := desktop.LogoSize(size)
		e := table[6+i*16:]
		e[0] = byte(size)
		e[1] = byte(size)
		e[4] = 1
		e[6] = 32
		binary.LittleEndian.PutUint32(e[8:], uint32(len(b)))
		binary.LittleEndian.PutUint32(e[12:], uint32(len(table)+len(images)))
		images = append(images, b...)
	}
	write(".tools/AirLink.ico", append(table, images...))
}

func write(file string, data []byte) {
	if err := os.WriteFile(file, data, 0600); err != nil {
		panic(err)
	}
}
