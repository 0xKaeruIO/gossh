package cmd

import (
	"strings"

	"github.com/spf13/cobra"
	"github.com/spf13/pflag"
)

const (
	helpLangZH = "zh"
	helpLangEN = "en"
)

// parseHelpLang extracts the help language from the value of the help flag,
// e.g. '-h en', '--help en' or '--help=en', and returns the args without it,
// since the help flag of cobra is a bool flag. Chinese is the default.
func parseHelpLang(args []string) (string, []string) {
	lang := helpLangZH
	out := make([]string, 0, len(args))

	for i := 0; i < len(args); i++ {
		arg := args[i]
		if arg == "--" {
			out = append(out, args[i:]...)
			break
		}

		name, value, hasValue := strings.Cut(arg, "=")
		if name != "-h" && name != "--help" {
			out = append(out, arg)
			continue
		}

		switch {
		case hasValue && isHelpLang(value):
		case !hasValue && i+1 < len(args) && isHelpLang(args[i+1]):
			i++
			value = args[i]
		default:
			out = append(out, arg)
			continue
		}

		if value == helpLangEN {
			lang = helpLangEN
		}

		out = append(out, name)
	}

	return lang, out
}

func isHelpLang(s string) bool {
	return s == helpLangZH || s == helpLangEN
}

// localizeHelpZH replaces the help messages of the command tree with Chinese.
func localizeHelpZH(root *cobra.Command) {
	root.InitDefaultHelpCmd()
	root.InitDefaultCompletionCmd()

	cobra.AddTemplateFunc("zhDefault", func(s string) string {
		return strings.ReplaceAll(s, "(default ", "(默认 ")
	})
	root.SetUsageTemplate(zhUsageTemplate)

	localizeCommandZH(root)
}

func localizeCommandZH(c *cobra.Command) {
	path := c.CommandPath()

	if t, ok := zhCommands[path]; ok {
		if t.Short != "" {
			c.Short = t.Short
		}
		if t.Long != "" {
			c.Long = t.Long
		}
		if t.Example != "" {
			c.Example = t.Example
		}
	}

	c.InitDefaultHelpFlag()

	flags := zhFlags[path]
	setUsage := func(f *pflag.Flag) {
		if usage, ok := flags[f.Name]; ok {
			f.Usage = usage
		}
	}
	c.Flags().VisitAll(setUsage)
	c.PersistentFlags().VisitAll(setUsage)

	if f := c.Flags().Lookup("help"); f != nil {
		f.Usage = zhHelpFlagUsage
	}

	for _, sub := range c.Commands() {
		localizeCommandZH(sub)
	}
}
