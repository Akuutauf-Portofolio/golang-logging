package belajar_go_lang_logging

import (
	"testing"

	"github.com/sirupsen/logrus"
)

// mengimplementasi pengujian logger
func TestLogger(t *testing.T) {
	// membuat object logger baru, cukup dengan menambahkan functon New()
	logger := logrus.New() // mengembalikan sebuah pointer logger

	// implementasi logger hampir mirip dengan fmt
	// namun bedannya di logger, akan menampilkan informasi waktu, level dan ket pesan log
	logger.Println("Hello Logger!")
}