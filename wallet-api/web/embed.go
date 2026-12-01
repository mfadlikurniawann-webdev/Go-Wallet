// Package web berisi tampilan (UI) sederhana untuk mencoba API dari browser.
//
// File HTML/CSS/JS di folder static/ ikut "ditanam" ke dalam binary Go saat compile
// (go:embed), jadi tidak perlu server frontend terpisah.
package web

import "embed"

//go:embed static
var Files embed.FS
