package cli

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"path/filepath"

	"github.com/MrKzya/statistiks/internal/report"
	"github.com/MrKzya/statistiks/internal/report/markdown"
	"github.com/MrKzya/statistiks/internal/report/text"
)

func (c config) writeTo(dst io.Writer, r *report.Data) error {
	w := bufio.NewWriter(dst)
	if c.Format == "md" {
		markdown.Write(w, r)
	} else {
		text.Write(w, r)
	}
	return w.Flush()
}

func (c config) export(r *report.Data) error {
	if c.Output == "" {
		return c.writeTo(os.Stdout, r)
	}
	return saveReport(c.Input, c.Output, func(w io.Writer) error { return c.writeTo(w, r) })
}

// Заменяем старый отчёт только после успешной записи и закрытия файла
func saveReport(input, output string, write func(io.Writer) error) error {
	src, err := os.Stat(input)
	if err != nil {
		return err
	}
	dst, err := os.Stat(output)
	if err == nil {
		if os.SameFile(src, dst) {
			return fmt.Errorf("выходной файл совпадает с входным")
		}
		if !dst.Mode().IsRegular() {
			return fmt.Errorf("ожидался обычный файл: %s", output)
		}
	} else if !os.IsNotExist(err) {
		return err
	}

	f, err := os.CreateTemp(filepath.Dir(output), ".statistiks-*")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	err = write(f)
	closeErr := f.Close()
	if err != nil {
		return err
	}
	if closeErr != nil {
		return closeErr
	}
	return os.Rename(f.Name(), output)
}
