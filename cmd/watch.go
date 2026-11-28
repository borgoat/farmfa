package cmd

import (
	"errors"
	"fmt"
	"os/exec"
	"strings"
	"time"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/spf13/cobra"

	"github.com/borgoat/farmfa/api"
)

// pollInterval is how often the applicant's screen checks for new Tocs.
const pollInterval = 2 * time.Second

// watchSession shows the applicant's session until it expires: who should join, how many Tocs are in,
// then the TOTP on demand. The session credentials only live in this process.
func watchSession(cmd *cobra.Command, cl *api.ClientWithResponses, creds *api.SessionCredentials, token string) error {
	ctx := cmd.Context()
	w := newWatch(creds, token,
		func() (*api.Session, error) { return getSession(ctx, cl, creds.Id) },
		func() (*api.TOTPCode, error) { return generateTotp(ctx, cl, creds) },
		copyToClipboard,
	)
	_, err := tea.NewProgram(w, tea.WithContext(ctx), tea.WithOutput(cmd.OutOrStdout())).Run()
	return err
}

type watch struct {
	token    string
	status   func() (*api.Session, error)
	generate func() (*api.TOTPCode, error)
	clip     func(string) error

	now      time.Time
	session  api.Session
	code     *api.TOTPCode
	fetching bool
	copied   bool
	expired  bool
	err      error
}

type (
	clockMsg  time.Time
	statusMsg struct {
		session *api.Session
		err     error
	}
	codeMsg struct {
		code *api.TOTPCode
		err  error
	}
	copiedMsg bool
)

func newWatch(creds *api.SessionCredentials, token string, status func() (*api.Session, error), generate func() (*api.TOTPCode, error), clip func(string) error) *watch {
	return &watch{
		token:    token,
		status:   status,
		generate: generate,
		clip:     clip,
		now:      time.Now(),
		session: api.Session{
			Id:            creds.Id,
			TocGroupId:    creds.TocGroupId,
			TocGroupKey:   creds.TocGroupKey,
			CreatedAt:     creds.CreatedAt,
			ExpiresAt:     creds.ExpiresAt,
			Ttl:           creds.Ttl,
			Complete:      creds.Complete,
			TocsInGroup:   creds.TocsInGroup,
			TocsThreshold: creds.TocsThreshold,
			TocsProvided:  creds.TocsProvided,
		},
	}
}

func (w *watch) Init() tea.Cmd {
	// Printed above the view, which would cut the token at the terminal's width.
	join := tea.Printf("Ask the other players to run:\n\n  farmfa session join %s\n", w.token)
	return tea.Batch(join, tick(), w.poll(0))
}

func tick() tea.Cmd {
	return tea.Every(time.Second, func(t time.Time) tea.Msg { return clockMsg(t) })
}

func (w *watch) poll(after time.Duration) tea.Cmd {
	status := w.status
	return tea.Tick(after, func(time.Time) tea.Msg {
		s, err := status()
		return statusMsg{s, err}
	})
}

func (w *watch) fetch() tea.Cmd {
	w.fetching = true
	generate := w.generate
	return func() tea.Msg {
		c, err := generate()
		return codeMsg{c, err}
	}
}

// expiresAt is when the oracle stops generating TOTPs for this session.
func (w *watch) expiresAt() time.Time {
	if w.code != nil {
		return w.code.SessionExpiresAt
	}
	return w.session.ExpiresAt
}

func (w *watch) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyPressMsg:
		switch msg.String() {
		case "q", "esc", "ctrl+c":
			return w, tea.Quit
		case "enter":
			if w.session.Complete && w.code == nil && !w.fetching {
				return w, w.fetch()
			}
		}

	case clockMsg:
		w.now = time.Time(msg)
		if !w.now.Before(w.expiresAt()) {
			w.expired = true
			return w, tea.Quit
		}
		if w.code != nil && !w.fetching && !w.now.Before(w.code.TotpExpiresAt) {
			return w, tea.Batch(tick(), w.fetch())
		}
		return w, tick()

	case statusMsg:
		w.err = msg.err
		if msg.err == nil {
			w.session = *msg.session
		}
		if !w.session.Complete {
			return w, w.poll(pollInterval)
		}

	case codeMsg:
		w.fetching, w.err = false, msg.err
		if msg.err != nil {
			return w, nil
		}
		w.code, w.copied = msg.code, false
		clip, totp := w.clip, msg.code.Totp
		return w, tea.Batch(
			tea.SetClipboard(totp),
			func() tea.Msg { return copiedMsg(clip(totp) == nil) },
		)

	case copiedMsg:
		w.copied = bool(msg)
	}
	return w, nil
}

var (
	bold  = lipgloss.NewStyle().Bold(true)
	faint = lipgloss.NewStyle().Faint(true)
)

func (w *watch) View() tea.View {
	var b strings.Builder
	left := func(t time.Time) time.Duration { return max(t.Sub(w.now), 0).Truncate(time.Second) }

	if w.expired {
		_, _ = fmt.Fprintf(&b, "Session %s has expired.\n", w.session.Id)
		return tea.NewView(b.String())
	}

	_, _ = fmt.Fprintf(&b, "Session %s, ends in %s\n\n", w.session.Id, left(w.expiresAt()))
	switch {
	case w.code != nil:
		_, _ = fmt.Fprintf(&b, "  %s   valid for %s\n", bold.Render(w.code.Totp), left(w.code.TotpExpiresAt))
		if w.copied {
			b.WriteString(faint.Render("  Copied to the clipboard.") + "\n")
		}
	case w.session.Complete:
		_, _ = fmt.Fprintf(&b, "%s Tocs are in. Press Enter to show the TOTP: the session then ends in %s.\n",
			bold.Render(fmt.Sprintf("%d of %d", w.session.TocsProvided, w.session.TocsThreshold)), time.Duration(w.session.Ttl)*time.Second)
	default:
		_, _ = fmt.Fprintf(&b, "%s Tocs are in, waiting for more…\n",
			bold.Render(fmt.Sprintf("%d of %d", w.session.TocsProvided, w.session.TocsThreshold)))
	}
	if w.err != nil {
		_, _ = fmt.Fprintf(&b, "\nError: %v\n", w.err)
	}
	b.WriteString(faint.Render("\nq: quit, this session can't be resumed") + "\n")
	return tea.NewView(b.String())
}

// copyToClipboard copies with the platform's clipboard command, as not every terminal supports
// the OSC 52 sequence of tea.SetClipboard (macOS Terminal doesn't).
func copyToClipboard(s string) error {
	for _, c := range [][]string{{"pbcopy"}, {"clip"}, {"wl-copy"}, {"xclip", "-selection", "clipboard"}} {
		if _, err := exec.LookPath(c[0]); err != nil {
			continue
		}
		cmd := exec.Command(c[0], c[1:]...)
		cmd.Stdin = strings.NewReader(s)
		return cmd.Run()
	}
	return errors.New("no clipboard command found")
}
