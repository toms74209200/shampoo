package budget

import "slices"

type Opening struct {
	Pending []byte
	Lines   []Line
}

func Open(pending []byte, lines []Line, branch, defaultBranch string) Opening {
	known := slices.ContainsFunc(lines, func(line Line) bool { return line.Task == branch })
	if len(pending) == 0 || slices.Contains([]string{defaultBranch, "HEAD"}, branch) || known {
		return Opening{Pending: pending}
	}
	return Opening{Lines: []Line{{Task: branch, Transition: "open", Kind: string(pending)}}}
}
