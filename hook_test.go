package belajar_go_lang_logging

import (
	"fmt"
	"testing"

	"github.com/sirupsen/logrus"
)

// implementasi dari hook
// untuk bisa melakukan implementasi hook, kita harus membuat kontrak (dari interface hook)

// membuat struct
type SampleHook struct {

}

// mengimplementasi function dari bawaan hook, wajib ada function (levels, dan fire)
// levels : digunakan sebagai acuan ketika level logger yang dikirim sesuai di acuan levels, maka akan ke trigger
// fire : adalah pemicu setelah tahapan levels, aksinya bisa kita tambahkan di sini

// function levels, mengembalikan slice level dari logrus
func (s SampleHook) Levels() []logrus.Level {
	// kalau ada event dengan level error dan warning, nanti hook akan di eksekusi
	return []logrus.Level{logrus.ErrorLevel, logrus.WarnLevel}
}

// function fire, mengembalikan error, dengan parameter entry
func (s SampleHook) Fire(entry *logrus.Entry) error {
	// kalau event mentrigger yang di function levels, maka kita mau melakukan apa

	// contoh di sini menampilkan informasi level dan message 
	// bisa dikembangkan lagi seperti contoh : jika ke trigger akan mengirimkan pesan ke via email, chat programmer
	fmt.Println("Sample Hook", entry.Level, entry.Message)

	return nil
}

func TestHook(t *testing.T) {
	// membuat object log baru
	logger := logrus.New()

	// menambahkan hook, dengan hook sample yang baru dibuat dengan menggunakan function AddHook()
	// hook bisa ditambahkan lebih dari satu, pada object logger
	logger.AddHook(SampleHook{})

	// menambahkan logging baru
	logger.Info("Hello Info") // tidak akan mentrigger hook, karena levelnya info
	logger.Warn("Hello Warning") // akan mentrigger hook, karena levelnya warning
}