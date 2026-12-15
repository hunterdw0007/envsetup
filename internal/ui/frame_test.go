package ui

import (
	"io"
	"strings"
	"testing"
)

func TestChooseWaitsForEnterAfterOutput(t *testing.T) {
	for _, tc := range []struct {
		printed bool
		want    string
	}{{false, "profile"}, {true, "shell/link"}} {
		tm := keys("\rjl\r")
		tm.out = io.Discard
		tm.chrome = &chrome{}
		if tc.printed {
			tm.printed = true
		}
		if got, ok := tm.Choose("Profile: home", tree()...); got != tc.want || !ok {
			t.Errorf("after output %v: got (%q, %v), want (%q, true)", tc.printed, got, ok, tc.want)
		}
		if tm.printed {
			t.Errorf("after output %v: the menu did not reset the pause", tc.printed)
		}
	}
}

func TestPrintMarksOutput(t *testing.T) {
	tm := &term{out: io.Discard, chrome: &chrome{}}
	tm.Print(Title, "envsetup v9.9.9", "Dry run: nothing changes")
	tm.Print(Welcome, "Hello.")
	if tm.printed {
		t.Error("the title and the welcome caused a pause before the menu")
	}
	if tm.chrome.title != "envsetup v9.9.9" || tm.chrome.badge != "Dry run: nothing changes" || strings.Join(tm.chrome.welcome, "") != "Hello." {
		t.Errorf("the frame did not keep the title, badge and welcome: %+v", *tm.chrome)
	}
	tm.Eprint(Fail, "That step didn't finish.")
	if !tm.printed {
		t.Error("an error message did not cause a pause before the menu")
	}
	t.Setenv("TERM", "dumb")
	dumb := &term{out: io.Discard, chrome: &chrome{}}
	dumb.Print(Title, "envsetup v9.9.9")
	if !dumb.printed || dumb.chrome.title != "" {
		t.Error("a dumb terminal did not print the title")
	}
}

func TestFrameShowsTitleBadgeAndWelcome(t *testing.T) {
	c := newColumns("Profile: none", tree())
	c.chrome = &chrome{title: "envsetup v9.9.9", badge: "Dry run: nothing changes", welcome: []string{"Welcome to envsetup."}}
	lines := screen(t, c, 120, 30)
	if !strings.HasPrefix(lines[0], "envsetup v9.9.9") || !strings.HasSuffix(lines[0], "Dry run: nothing changes") {
		t.Errorf("want the title on the left and the badge on the right: %q", lines[0])
	}
	if !strings.Contains(lines[2], "Welcome") || row(lines, "Welcome to envsetup.") != row(lines, "> Select profile") {
		t.Errorf("want the welcome in the left column at the top level:\n%s", strings.Join(lines, "\n"))
	}
	drive(c, "j", "l")
	if lines := screen(t, c, 120, 30); row(lines, "Welcome to envsetup.") != "" {
		t.Errorf("inside a group, the left column still shows the welcome:\n%s", strings.Join(lines, "\n"))
	}
	if !c.View().AltScreen {
		t.Error("the menu does not use the whole terminal")
	}
	if !newListConfirm("Changes:", nil, "Go?").View().AltScreen || !newToggles("Extras", toggleItems(), nil, nil).View().AltScreen {
		t.Error("the screen of changes or a toggle list does not use the whole terminal")
	}
}

func TestPaneKeepsItsWidth(t *testing.T) {
	for width := 6; width <= 30; width++ {
		for _, title := range []string{"", "Profile: work (full)  /query"} {
			for _, l := range strings.Split(pane(title, "a line that is longer than the pane", width, 4, true), "\n") {
				if got := len([]rune(ansi.ReplaceAllString(l, ""))); got != width {
					t.Errorf("width %d, title %q: a line is %d wide: %q", width, title, got, l)
				}
			}
		}
	}
}

func TestOnlyTheMenuWaitsAndShowsTheWelcome(t *testing.T) {
	tm := keys("\r")
	tm.out = io.Discard
	tm.chrome = &chrome{welcome: []string{"Welcome."}}
	tm.printed = true
	if got, ok := tm.Choose("What kind of machine is this?", Options("work", "home")...); got != "work" || !ok {
		t.Errorf("a list in an action: got (%q, %v), want (work, true) without a wait", got, ok)
	}
	if !tm.printed || tm.chrome.welcome != nil {
		t.Errorf("a list in an action: want the wait kept for the menu and the welcome gone, got printed %v, welcome %q", tm.printed, tm.chrome.welcome)
	}
	tm = keys("\r\r")
	tm.out = io.Discard
	tm.chrome = &chrome{welcome: []string{"Welcome."}}
	tm.printed = true
	if got, _ := tm.Choose("Profile: none", tree()...); got != "profile" || tm.printed || tm.chrome.welcome != nil {
		t.Errorf("the menu: got %q, printed %v, welcome %q; want profile after a wait, and the welcome used up", got, tm.printed, tm.chrome.welcome)
	}
}

func TestListWithoutDescriptionsHasOneColumn(t *testing.T) {
	lines := screen(t, newColumns("Do you have sudo on this machine?", Options("full", "lite")), 120, 20)
	if strings.Contains(strings.Join(lines, "\n"), "About") || !strings.HasSuffix(row(lines, "> full"), "│") || strings.Count(row(lines, "> full"), "│") != 2 {
		t.Errorf("want one box across the width:\n%s", strings.Join(lines, "\n"))
	}
}
