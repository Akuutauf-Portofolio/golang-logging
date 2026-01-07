package belajar_go_lang_logging

import (
	"os"
	"testing"

	"github.com/sirupsen/logrus"
)

// imeplementasi output logger ke dalam file
func TestOutput(t *testing.T) {
	// membuat object logger
	logger := logrus.New()

	// membuat file baru untuk mengganti lokasi tujuan penulisan logger
	// dengan beberapa perizinan berikut :
	// flag :
	// O_Append (untuk menambahkan baris baru ke dalam file),
	// O_Create (membuat file baru, jika belum ada)
	// O_Wronly (membuat file hanya untuk write saja, tanpa membacanya)
	// permission : 0666
	file, _ := os.OpenFile("application.log", os.O_APPEND | os.O_CREATE | os.O_WRONLY, 0666)

	// mengubah lokasi penulisan log default pada logrus ke dalam file yang baru saja dibuat
	// set output membutuhkan parameter nya io.writter
	logger.SetOutput(file) // file juga termasuk ke dalam io.writter

	// membuat beberapa log
	logger.Info("This is Info")
	logger.Warn("This is Warning")
	logger.Error("This is Error")
	logger.Fatal("This is Fatal")
}