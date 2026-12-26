package cli

import (
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/MrKzya/statistiks/internal/model"
	"github.com/MrKzya/statistiks/internal/report"
)

func readReport(t *testing.T, path string) string {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

func TestExportFile(t *testing.T) {
	for _, format := range []string{"text", "md"} {
		t.Run(format, func(t *testing.T) {
			args := []string{"-format", format, "-user", "user2", "-behavior", "-awards"}
			want := runCLI(t, groupChat, 0, args...)
			path := filepath.Join(t.TempDir(), "Мой отчёт."+format)
			if err := os.WriteFile(path, []byte("старый отчёт"), 0600); err != nil {
				t.Fatal(err)
			}
			out := runCLI(t, groupChat, 0, append(args, "-output", path)...)
			if out != "" || readReport(t, path) != want {
				t.Error("Содержимое файла не совпадает с выводом в stdout")
			}
		})
	}
}

func TestExportErrors(t *testing.T) {
	for _, tc := range []struct {
		args []string
		code int
		want string
	}{
		{[]string{"-format", "html"}, 2, "неизвестный формат"},
		{[]string{"-output="}, 2, "не указано"},
		{[]string{"-output", "missing/report.md"}, 1, "Ошибка записи"},
		{[]string{"-output", "data"}, 1, "обычный файл"},
		{[]string{"-output", "data/result.json"}, 1, "совпадает"},
		{[]string{"-format", "md", "-output", "./data/../data/result.json"}, 1, "совпадает"},
	} {
		t.Run(strings.Join(tc.args, " "), func(t *testing.T) {
			diagnostic := runCLI(t, groupChat, tc.code, tc.args...)
			if !strings.Contains(diagnostic, tc.want) {
				t.Error(diagnostic)
			}
			if readReport(t, "data/result.json") != groupChat {
				t.Fatal("Входной файл изменён")
			}
		})
	}
}

func TestProtectInputLinks(t *testing.T) {
	for _, tc := range []struct {
		name string
		link func(string, string) error
	}{
		{"символическая", os.Symlink}, {"жёсткая", os.Link},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			input := filepath.Join(dir, "input.json")
			output := filepath.Join(dir, "out.md")
			if err := os.WriteFile(input, []byte(groupChat), 0600); err != nil {
				t.Fatal(err)
			}
			if err := tc.link(input, output); err != nil {
				t.Skip(err)
			}
			diagnostic := runCLI(t, groupChat, 1, "-input", input, "-format", "md", "-output", output)
			if !strings.Contains(diagnostic, "совпадает") || readReport(t, input) != groupChat || readReport(t, output) != groupChat {
				t.Fatal("Нарушена защита входного файла")
			}
		})
	}
}

func TestFailedWrite(t *testing.T) {
	t.Chdir(t.TempDir())
	for _, path := range []string{"input", "output"} {
		if err := os.WriteFile(path, []byte("исходный файл"), 0600); err != nil {
			t.Fatal(err)
		}
	}
	failure := errors.New("нет места")
	err := saveReport("input", "output", func(w io.Writer) error {
		_, err := io.WriteString(w, "неполный отчёт")
		if err != nil {
			t.Fatal(err)
		}
		return failure
	})
	if !errors.Is(err, failure) || readReport(t, "output") != "исходный файл" {
		t.Fatal("Ошибка записи не обработана")
	}
	entries, err := os.ReadDir(".")
	if err != nil || len(entries) != 2 {
		t.Fatal("Остался временный файл")
	}
}

type failedWriter struct{}

func (failedWriter) Write([]byte) (int, error) { return 0, io.ErrClosedPipe }

func TestReportWriterError(t *testing.T) {
	for _, format := range []string{"text", "md"} {
		cfg := config{Format: format, Options: report.Options{Top: 10}}
		r, err := report.Prepare(model.Chat{}, cfg.Options)
		if err != nil {
			t.Fatal(err)
		}
		if err := cfg.writeTo(failedWriter{}, r); !errors.Is(err, io.ErrClosedPipe) {
			t.Errorf("%s: ошибка записи потеряна", format)
		}
	}
}
