package ui

import (
	"testing"

	"readme-finder-go/internal/config"
	"readme-finder-go/internal/domain"

	tea "github.com/charmbracelet/bubbletea"
)

// TestModel_Update_KeyHandling はキーボード入力イベントの処理をテストします。
func TestModel_Update_KeyHandling(t *testing.T) {
	cfg := config.Default()
	items := []domain.SearchItem{
		{RelativePath: "README.md", Summary: "Example summary"},
	}

	tests := []struct {
		name          string
		initialQuery  string
		msg           tea.Msg
		expectedQuery string
		shouldQuit    bool
	}{
		{
			name:          "通常の英字 'a' が追加されること",
			initialQuery:  "",
			msg:           tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'a'}},
			expectedQuery: "a",
		},
		{
			name:          "通常の日本語 'あ' が追加されること",
			initialQuery:  "",
			msg:           tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'あ'}},
			expectedQuery: "あ",
		},
		{
			name:          "制御文字ヌル文字 \\x00 が無視されること",
			initialQuery:  "abc",
			msg:           tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{0}},
			expectedQuery: "abc",
		},
		{
			name:          "制御文字 \\x1f が無視されること",
			initialQuery:  "abc",
			msg:           tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{0x1f}},
			expectedQuery: "abc",
		},
		{
			name:          "バックスペースキーで文字が削除されること",
			initialQuery:  "abc",
			msg:           tea.KeyMsg{Type: tea.KeyBackspace},
			expectedQuery: "ab",
		},
		{
			name:          "Ctrl+U でクエリがクリアされること",
			initialQuery:  "abc",
			msg:           tea.KeyMsg{Type: tea.KeyCtrlU},
			expectedQuery: "",
		},
		{
			name:          "スペースキーでスペースが追加されること",
			initialQuery:  "abc",
			msg:           tea.KeyMsg{Type: tea.KeySpace},
			expectedQuery: "abc ",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			m := NewModel(cfg, items)
			m.query = []rune(tt.initialQuery)
			m.refreshMatches()

			newModel, cmd := m.Update(tt.msg)
			res, ok := newModel.(Model)
			if !ok {
				t.Fatalf("Update が想定外のモデル型を返しました")
			}

			if string(res.query) != tt.expectedQuery {
				t.Errorf("期待値 %q, 実際の結果 %q", tt.expectedQuery, string(res.query))
			}

			if tt.shouldQuit {
				if cmd == nil {
					t.Errorf("tea.Quit コマンドが期待されましたが、nil でした")
				}
			}
		})
	}
}
