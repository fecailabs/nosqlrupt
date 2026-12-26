package banner

const art = "" +
	"  _  _  ___  _  _  ___  _   _\n" +
	" | \\| |/ _ \\| \\| |/ _ \\| | | |\n" +
	" | .` | (_) | .` | (_) | |_| |\n" +
	" |_|\\_|\\___/|_|\\_|\\___/ \\___/\n"

func Render(version string, color bool) string {
	tag := "        github.com/fecailabs  v" + version
	if color {
		return "\x1b[35m" + art + "\x1b[0m\x1b[90m" + tag + "\x1b[0m\n"
	}
	return art + tag + "\n"
}
