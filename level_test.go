package belajar_go_lang_logging

import (
	"testing"

	"github.com/sirupsen/logrus"
)

// implementasi level logrus
func TestLevel(t *testing.T) {
	logger := logrus.New()

	// untuk mengatur agar level trace hingga keatasnya akan ditampilkan
	logger.SetLevel(logrus.TraceLevel)

	// imeplementasi level logger dari terendah hingga ke tertinggi
	logger.Trace("This is Trace")
	logger.Debug("This is Debug")
	logger.Info("This is Info")
	logger.Error("This is Error")
	logger.Warn("This is Warning")

	// kalau menggunakan level fatal, aplikasi langsung berhenti dan tidak menjalankan sampai kode dibawahnya
	// logger.Fatal("This is Fatal") 
}