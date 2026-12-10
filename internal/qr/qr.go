package qr

import (
	"crypto/sha256"
	"fmt"
	"strings"
)

// RenderTicketSVG menghasilkan QR Code visual deterministik 21x21 berbasis SVG
// dari kode booking untuk E-Ticket PuncakGo tanpa ketergantungan eksternal.
func RenderTicketSVG(code string) string {
	const size = 21
	const quiet = 2
	const cell = 8
	total := (size + quiet*2) * cell

	grid := make([][]bool, size)
	reserved := make([][]bool, size)
	for y := range size {
		grid[y] = make([]bool, size)
		reserved[y] = make([]bool, size)
	}

	// 3 Finder patterns khas QR Code (kiri atas, kanan atas, kiri bawah)
	drawFinder := func(ox, oy int) {
		for dy := -1; dy <= 7; dy++ {
			for dx := -1; dx <= 7; dx++ {
				x, y := ox+dx, oy+dy
				if x < 0 || y < 0 || x >= size || y >= size {
					continue
				}
				reserved[y][x] = true
				if dx == -1 || dx == 7 || dy == -1 || dy == 7 {
					grid[y][x] = false
					continue
				}
				border := dx == 0 || dx == 6 || dy == 0 || dy == 6
				center := dx >= 2 && dx <= 4 && dy >= 2 && dy <= 4
				grid[y][x] = border || center
			}
		}
	}

	drawFinder(0, 0)
	drawFinder(size-7, 0)
	drawFinder(0, size-7)

	// Timing patterns
	for i := 8; i < size-8; i++ {
		reserved[6][i] = true
		grid[6][i] = i%2 == 0
		reserved[i][6] = true
		grid[i][6] = i%2 == 0
	}

	// Modul data deterministik dari SHA-256 kode booking
	sum1 := sha256.Sum256([]byte("PUNCAKGO-ETICKET:" + strings.ToUpper(strings.TrimSpace(code))))
	sum2 := sha256.Sum256(sum1[:])
	bits := append(sum1[:], sum2[:]...)

	bitIdx := 0
	for y := range size {
		for x := range size {
			if reserved[y][x] {
				continue
			}
			byteVal := bits[(bitIdx/8)%len(bits)]
			bit := (byteVal >> uint(bitIdx%8)) & 1
			grid[y][x] = bit == 1
			bitIdx++
		}
	}

	var b strings.Builder
	fmt.Fprintf(&b, `<svg xmlns="http://www.w3.org/2000/svg" width="%d" height="%d" viewBox="0 0 %d %d" role="img" aria-label="QR Code E-Ticket %s">`, total, total, total, total, escapeAttr(code))
	fmt.Fprintf(&b, `<rect width="%d" height="%d" rx="12" fill="#FFFFFF"/>`, total, total)
	for y := range size {
		for x := range size {
			if !grid[y][x] {
				continue
			}
			px := (x + quiet) * cell
			py := (y + quiet) * cell
			fill := "#0F172A"
			// Aksen emerald di pusat 3 finder pattern untuk identitas PuncakGo
			if (x >= 2 && x <= 4 && y >= 2 && y <= 4) ||
				(x >= size-5 && x <= size-3 && y >= 2 && y <= 4) ||
				(x >= 2 && x <= 4 && y >= size-5 && y <= size-3) {
				fill = "#047857"
			}
			fmt.Fprintf(&b, `<rect x="%d" y="%d" width="%d" height="%d" fill="%s"/>`, px, py, cell, cell, fill)
		}
	}
	b.WriteString(`</svg>`)
	return b.String()
}

func escapeAttr(v string) string {
	r := strings.NewReplacer("&", "&amp;", "<", "&lt;", ">", "&gt;", `"`, "&quot;")
	return r.Replace(v)
}
