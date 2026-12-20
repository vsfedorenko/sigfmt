package configfile

import (
	"strconv"

	"github.com/editorconfig/editorconfig-core-go/v2"

	"github.com/vsfedorenko/sigfmt/internal/config"
)

// editorConfig returns the settings the .editorconfig files above the
// file set for it: line-length from max_line_length and tab-width from
// tab_width, which defaults to indent_size as the EditorConfig
// specification says. A value that is not a positive number, such as
// `off`, sets nothing, as editors ignore it.
func editorConfig(ec *editorconfig.Config, filename string) (config.Settings, error) {
	def, err := ec.Load(filename)
	if err != nil {
		return config.Settings{}, err
	}
	var s config.Settings
	s.LineLength = positive(def.Raw["max_line_length"])
	s.TabWidth = positive(def.Raw["tab_width"])
	if s.TabWidth == nil {
		s.TabWidth = positive(def.Raw["indent_size"])
	}
	return s, nil
}

func positive(value string) *int {
	n, err := strconv.Atoi(value)
	if err != nil || n <= 0 {
		return nil
	}
	return &n
}
