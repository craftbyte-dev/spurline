package cli

import (
	"fmt"
	"sort"
	"strings"

	"github.com/craftbyte-dev/spurline/explain"
	"github.com/craftbyte-dev/spurline/frost"
	"github.com/craftbyte-dev/spurline/must"
	"github.com/craftbyte-dev/spurline/ripeness"
	"github.com/craftbyte-dev/spurline/spray"
	"github.com/craftbyte-dev/spurline/trellis"
	"github.com/craftbyte-dev/spurline/variety"
)

func init() {
	register("completion", command{
		summary: "a shell completion script for bash, zsh or fish",
		usage:   "spurline completion bash|zsh|fish",
		run:     runCompletion,
	})
	examples["completion"] = "spurline completion bash"
}

// spaced escapes the spaces in a name for a shell word list.
func spaced(name string) string { return strings.ReplaceAll(name, " ", "\\ ") }

// optionValues are the words an option's value can complete to.
func optionValues() map[string][]string {
	var vars, systems, stages, nozzles, styles, products []string
	for _, v := range variety.All() {
		vars = append(vars, spaced(v.Name))
	}
	for _, s := range trellis.All() {
		systems = append(systems, spaced(s.Name))
	}
	for _, s := range frost.ByOrder() {
		stages = append(stages, spaced(s.Name))
	}
	for _, n := range spray.Nozzles {
		nozzles = append(nozzles, n.Colour)
	}
	for k := range ripeness.Styles {
		styles = append(styles, k)
	}
	for k := range must.Correctors {
		products = append(products, k)
	}
	sort.Strings(styles)
	sort.Strings(products)
	return map[string][]string{
		"--variety": vars, "--system": systems, "--trellis": systems, "--stage": stages, "--nozzle": nozzles,
		"--style": styles, "--product": products, "--units": {"metric", "us"}, "--method": {"average", "sine"},
		"--colour": {"variety", "rootstock", "age", "yield"}, "--sort": {"id", "age", "area", "yield"},
		"--formula": {"vinifera", "hybrid", "concord", "large\\ hybrid"}, "--zone": {"a", "b", "ci", "cii", "ciii", "none"},
		"--end": {"anchor", "strut", "brace"}, "--only": {"powdery", "downy"},
	}
}

func optionWords(cmd string) string {
	var words []string
	for _, f := range optionsOf(cmd) {
		words = append(words, "--"+f.Name)
	}
	return strings.Join(words, " ")
}

func runCompletion(e env, args []string) error {
	fs := flags("completion")
	shells, err := manyFiles(fs, args)
	if err != nil {
		return err
	}
	if len(shells) != 1 {
		return usagef("name one shell: bash, zsh or fish")
	}
	all := strings.Join(append(names(), "help", "version"), " ")
	values := optionValues()
	var b strings.Builder
	switch shells[0] {
	case "bash":
		b.WriteString("# spurline completion for bash: source this file, or put it in bash_completion.d\n")
		b.WriteString("_spurline() {\n  local cur=${COMP_WORDS[COMP_CWORD]} prev=${COMP_WORDS[COMP_CWORD-1]}\n")
		fmt.Fprintf(&b, "  if [ \"$COMP_CWORD\" -eq 1 ]; then\n    COMPREPLY=($(compgen -W %q -- \"$cur\"))\n    return\n  fi\n", all)
		fmt.Fprintf(&b, "  if [ \"${COMP_WORDS[1]}\" = help ]; then\n    COMPREPLY=($(compgen -W %q -- \"$cur\"))\n    return\n  fi\n",
			strings.Join(names(), " "))
		fmt.Fprintf(&b, "  if [ \"${COMP_WORDS[1]}\" = explain ]; then\n    COMPREPLY=($(compgen -W %q -- \"$cur\"))\n    return\n  fi\n",
			strings.Join(explain.Topics(), " "))
		b.WriteString("  case $prev in\n")
		opts := make([]string, 0, len(values))
		for k := range values {
			opts = append(opts, k)
		}
		sort.Strings(opts)
		for _, opt := range opts {
			fmt.Fprintf(&b, "    %s) COMPREPLY=($(compgen -W %q -- \"$cur\")); return ;;\n", opt, strings.Join(values[opt], " "))
		}
		b.WriteString("  esac\n  case ${COMP_WORDS[1]} in\n")
		for _, n := range names() {
			fmt.Fprintf(&b, "    %s) opts=%q ;;\n", n, optionWords(n))
		}
		b.WriteString("    *) opts=\"\" ;;\n  esac\n")
		b.WriteString("  if [[ $cur == -* ]]; then\n    COMPREPLY=($(compgen -W \"$opts\" -- \"$cur\"))\n  else\n    COMPREPLY=($(compgen -f -- \"$cur\"))\n  fi\n}\n")
		b.WriteString("complete -o filenames -F _spurline spurline\n")
	case "zsh":
		b.WriteString("#compdef spurline\n# spurline completion for zsh: put this file on your fpath as _spurline\n")
		b.WriteString("_spurline() {\n  local -a cmds\n  cmds=(\n")
		for _, n := range names() {
			fmt.Fprintf(&b, "    %q\n", n+":"+strings.ReplaceAll(commands[n].summary, ":", ""))
		}
		b.WriteString("  )\n  if (( CURRENT == 2 )); then\n    _describe command cmds\n    return\n  fi\n  case $words[2] in\n")
		for _, n := range names() {
			if n == "explain" {
				fmt.Fprintf(&b, "    explain) _values topic %s ;;\n", strings.Join(explain.Topics(), " "))
				continue
			}
			fmt.Fprintf(&b, "    %s) _arguments %s '*:file:_files' ;;\n", n, zshOptions(n, values))
		}
		b.WriteString("  esac\n}\n_spurline \"$@\"\n")
	case "fish":
		b.WriteString("# spurline completion for fish: put this file in ~/.config/fish/completions\n")
		b.WriteString("complete -c spurline -f\n")
		for _, n := range names() {
			fmt.Fprintf(&b, "complete -c spurline -n __fish_use_subcommand -a %s -d %q\n", n, commands[n].summary)
		}
		for _, n := range names() {
			for _, f := range optionsOf(n) {
				line := fmt.Sprintf("complete -c spurline -n '__fish_seen_subcommand_from %s' -l %s -d %q", n, f.Name, f.Usage)
				if v, ok := values["--"+f.Name]; ok {
					line += fmt.Sprintf(" -xa %q", strings.ReplaceAll(strings.Join(v, " "), "\\ ", "_"))
				}
				b.WriteString(line + "\n")
			}
		}
		fmt.Fprintf(&b, "complete -c spurline -n '__fish_seen_subcommand_from explain' -a %q\n", strings.Join(explain.Topics(), " "))
	default:
		return usagef("no completion for %q: bash, zsh or fish", shells[0])
	}
	_, err = fmt.Fprint(e.stdout, b.String())
	return err
}

func zshOptions(cmd string, values map[string][]string) string {
	var parts []string
	for _, f := range optionsOf(cmd) {
		u := strings.NewReplacer("'", "", "[", "(", "]", ")", ":", " ").Replace(f.Usage)
		spec := fmt.Sprintf("'--%s[%s]", f.Name, u)
		if v, ok := values["--"+f.Name]; ok {
			spec += fmt.Sprintf(":%s:(%s)", f.Name, strings.Join(v, " "))
		}
		parts = append(parts, spec+"'")
	}
	return strings.Join(parts, " ")
}
