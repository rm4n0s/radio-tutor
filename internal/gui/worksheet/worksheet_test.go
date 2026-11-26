package worksheet

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/rm4n0s/errors"
	"github.com/rm4n0s/glutter/foundation"
	"github.com/rm4n0s/glutter/gluttertest"
	m "github.com/rm4n0s/glutter/material"
	"github.com/rm4n0s/radio-tutor/internal/core/audio"
	"github.com/rm4n0s/radio-tutor/internal/core/progress"
	"github.com/rm4n0s/radio-tutor/internal/core/settings"
	"github.com/rm4n0s/radio-tutor/internal/gui/student"
	"github.com/rm4n0s/radio-tutor/internal/gui/testutil"
)

const bannerText = "Solve the exercises on paper. Write the number of each exercise next to its solution."

func TestWorksheetShowsTheExercises(t *testing.T) {
	h := pump(t, config{})
	for _, text := range []string{
		bannerText, "Worksheet 1", "Shade the half", "Name the fraction", "B2",
		"Draw a circle, cut it into 2 equal parts and shade 1 part.",
		"2 selected", "Check my answers",
	} {
		if !h.has(text) {
			t.Errorf("the worksheet does not show %q", text)
		}
	}
	for _, k := range []string{KeyBanner, KeyCardPrefix + exShade, KeyCardPrefix + exName, KeyBadgePrefix + exShade, KeyBadgePrefix + exName} {
		if !h.HasKey(k) {
			t.Errorf("no widget with the key %s", k)
		}
	}
	// Only the first exercise has a recording.
	if !h.HasKey(KeySpeakerPrefix + exShade) {
		t.Error("the exercise with prompt.ogg has no speaker button")
	}
	if h.HasKey(KeySpeakerPrefix + exName) {
		t.Error("an exercise without prompt.ogg has a speaker button")
	}
	if h.HasKey(KeyCardPrefix + exSum) {
		t.Error("the second worksheet's exercise is on the first worksheet")
	}
}

func TestWorksheetShowsStatesAttemptsAndHints(t *testing.T) {
	h := pump(t, config{change: func(p *progress.Progress) {
		lessonDone(p)
		p.Exercises[exShade] = progress.ExerciseProgress{State: progress.StatePassed, Attempts: 1, PassedBy: progress.PassedByAI}
		p.Exercises[exName] = progress.ExerciseProgress{Attempts: 1, HintsShown: 1}
	}})
	if !h.has("Passed") {
		t.Error("the passed exercise is not marked")
	}
	if !h.has("Hint 1: How many slices are there in all?") || !h.HasKey(KeyHintPrefix+exName+"-1") {
		t.Error("the unlocked hint is not shown")
	}
	// A passed exercise cannot be ticked and is not selected; only the other one is.
	if !h.has("1 selected") {
		t.Error("only the available exercise should be selected")
	}
	if h.Widget(key(KeySelectPrefix + exShade)).(*m.Checkbox).Value().OrElse(true) {
		t.Error("the passed exercise is ticked")
	}
}

func TestWorksheetNeedsReviewAndAttemptsLeft(t *testing.T) {
	h := pump(t, config{change: func(p *progress.Progress) {
		lessonDone(p)
		p.Exercises[exShade] = progress.ExerciseProgress{State: progress.StateNeedsReview, Attempts: 3}
	}})
	if !h.has("A parent will look at this exercise. You can go on!") {
		t.Error("the exercise that needs a review has no message")
	}
	// The exercise with a limit shows its tries; the one without does not.
	h2 := pump(t, config{change: func(p *progress.Progress) {
		lessonDone(p)
		p.Exercises[exShade] = progress.ExerciseProgress{Attempts: 1}
	}})
	if h2.has("Tries left: 2") {
		// exShade has the default of 3 tries and 1 is used.
		return
	}
	t.Error("the tries left are not shown")
}

func TestSelectionAndCheckButton(t *testing.T) {
	h := pump(t, config{})
	h.TapKey(KeySelectPrefix + exShade)
	if !h.has("1 selected") {
		t.Fatal("unticking one exercise should leave one selected")
	}
	h.TapKey(KeySelectPrefix + exName)
	if !h.has("Choose at least one exercise.") {
		t.Fatal("nothing selected should say so")
	}
	// Tapping the disabled button does nothing.
	h.Tap(key(KeyCheck))
	h.PumpAndSettle()
	if h.HasKey(KeyQR) || h.HasKey(KeyGrading) {
		t.Fatal("Check my answers opened a submission with no exercise selected")
	}
	h.TapKey(KeySelectPrefix + exName)
	if !h.has("1 selected") {
		t.Error("ticking an exercise again should select it")
	}
}

func TestWorksheetGreek(t *testing.T) {
	h := pump(t, config{locale: "el_GR.UTF-8"})
	for _, text := range []string{
		"Λύσε τις ασκήσεις στο χαρτί. Γράψε τον αριθμό κάθε άσκησης δίπλα στη λύση της.",
		"Φύλλο ασκήσεων 1", "Έλεγχος των απαντήσεων", "Επιλέχθηκαν 2",
	} {
		if !h.has(text) {
			t.Errorf("the Greek worksheet does not show %q", text)
		}
	}
}

func TestPromptAudioPlaysAndStops(t *testing.T) {
	sink := audio.NewFakeSink(audio.NewFakeClock(time.Date(2026, 10, 30, 12, 0, 0, 0, time.UTC)))
	h := pump(t, config{sink: func(context.Context) (audio.Sink, error) { return sink, nil }})
	h.tap(KeySpeakerPrefix + exShade)
	h.whileBusy("the sink to start", func() bool { return len(sink.Calls()) > 0 })
	h.whileBusy("the Stop button", func() bool { return h.has("Stop") })
	h.tap(KeySpeakerPrefix + exShade)
	h.whileBusy("the Listen button", func() bool { return h.has("Listen") })
	calls := sink.Calls()
	if len(calls) < 2 {
		t.Fatalf("sink calls %v, want a start and a stop", calls)
	}
	if calls[0] != "start" || calls[len(calls)-1] != "stop" {
		t.Errorf("sink calls %v, want start first and stop last", calls)
	}
}

func TestPromptAudioFailureIsShown(t *testing.T) {
	h := pump(t, config{sink: func(context.Context) (audio.Sink, error) {
		s := audio.NewFakeSink(audio.NewFakeClock(time.Now()))
		s.FailStartWith(context.DeadlineExceeded)
		return s, nil
	}})
	h.tap(KeySpeakerPrefix + exShade)
	h.whileBusy("the message", func() bool { return h.has("The sound could not be played.") })
}

// TestPromptAudioOfAClosedScreen starts the prompt audio, closes the screen while
// the sink opens, and lets the work end afterwards: with a real failure, Glutter
// reports it once as GoErrUndelivered (nobody is left to show it) and the app's
// log, which is Glutter's default reporter, keeps the failure with its tag and
// route; with the cancellation of the screen's context, nothing is reported.
func TestPromptAudioOfAClosedScreen(t *testing.T) {
	tests := []struct {
		name string
		// open is the sink factory: it ends when ended is closed (a real failure
		// of the device) or when the context of the screen ends.
		open       func(ctx context.Context, ended <-chan struct{}) (audio.Sink, error)
		wantReport bool
	}{
		{"a real failure is reported", func(_ context.Context, ended <-chan struct{}) (audio.Sink, error) {
			<-ended // ignores the context, as work that has no cancellation does
			return nil, errors.New("TestSinkUnavailable", "the sound device is gone")
		}, true},
		{"the cancellation of the screen is not reported", func(ctx context.Context, _ <-chan struct{}) (audio.Sink, error) {
			<-ctx.Done()
			return nil, errors.NewErr("TestSinkCanceled", ctx.Err())
		}, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var logged testutil.ErrorLog
			started, ended, returned := make(chan struct{}), make(chan struct{}), make(chan struct{})
			h := pump(t, config{logged: &logged, sink: func(ctx context.Context) (audio.Sink, error) {
				close(started)
				defer close(returned)
				return tt.open(ctx, ended)
			}})
			h.tap(KeySpeakerPrefix + exShade)
			select {
			case <-started:
			case <-time.After(waitLimit):
				t.Fatal("the sink factory was not called")
			}
			h.PopRoute() // the worksheet screen closes while its work runs
			h.PumpAndSettle()
			close(ended)
			select {
			case <-returned:
			case <-time.After(waitLimit):
				t.Fatal("the sink factory did not return")
			}
			// The report, if any, is handed to the UI thread: give it time to arrive.
			var reported []error
			for deadline := time.Now().Add(reportWait); time.Now().Before(deadline) && len(reported) == 0; {
				h.FlushPosted()
				h.Pump(20 * time.Millisecond)
				reported = append(reported, h.TakeErrors()...)
				time.Sleep(2 * time.Millisecond)
			}
			if !tt.wantReport {
				if len(reported) != 0 {
					t.Fatalf("the cancellation of the screen was reported: %v", reported)
				}
				return
			}
			if len(reported) != 1 {
				t.Fatalf("reported %d errors, want 1: %v", len(reported), reported)
			}
			report, ok := errors.FromError(reported[0])
			if !ok || report.Tag != m.TagGoErrUndelivered {
				t.Fatalf("reported %v, want the tag %s", reported[0], m.TagGoErrUndelivered)
			}
			if foundation.IsRecoveredPanic(report) {
				t.Error("the report is a recovered panic, so the app would treat it as a crash")
			}
			if got := report.Metadata["reason"]; got != "disposed" {
				t.Errorf("reason = %v, want disposed", got)
			}
			all := errors.All(report)
			if len(all) < 2 {
				t.Fatalf("errors.All has %d errors, want the report and the failure", len(all))
			}
			if all[1].Tag != "TestSinkUnavailable" || !all[1].HasRoute(promptAudioRoute) {
				t.Errorf("the failure is %s, route %s, want the route %s", all[1].Tag, all[1].Route(), promptAudioRoute)
			}
			// The app gives Glutter no reporter of its own (see windowOpts), so
			// Glutter's default logs the report through the app's log.
			m.DefaultErrorReporter(h.Env.Log)(report)
			entries := logged.Errors()
			if len(entries) != 1 {
				t.Fatalf("the app logged %d errors, want 1: %v", len(entries), entries)
			}
			logReport, ok := errors.FromError(entries[0])
			if !ok || logReport.Tag != m.TagGoErrUndelivered {
				t.Fatalf("the app logged %v, want the report", entries[0])
			}
			if got := logReport.Metadata["originalTag"]; got != "TestSinkUnavailable" {
				t.Errorf("the log has originalTag %v, want TestSinkUnavailable", got)
			}
			if got, _ := logReport.Metadata["originalRoute"].(string); !strings.Contains(got, promptAudioRoute) {
				t.Errorf("the log has originalRoute %q, want it to contain %s", got, promptAudioRoute)
			}
		})
	}
}

// reportWait is how long the test of a closed screen waits for a report, which
// it expects not to come in one of its cases.
const reportWait = 300 * time.Millisecond

// promptAudioRoute is the route of the error of the sink factory, from the
// method that called State.GoErr down to the Tag.
const promptAudioRoute = "screenState.speak->StateOf[...].GoErr->StateOf[...].GoErr.func1->screenState.speak.func1->promptAudio.Toggle->TestPromptAudioOfAClosedScreen.func3.1->TestPromptAudioOfAClosedScreen.func1.TestSinkUnavailable"

func TestTooManyExercisesIsRefused(t *testing.T) {
	// The limit of one submission is 10 and a worksheet may have more exercises;
	// the fixture has two, so the state is given ten more.
	h := pump(t, config{})
	st := h.stateOf()
	for i := range 10 {
		id := "extra-" + string(rune('a'+i))
		st.sheet.Exercises = append(st.sheet.Exercises, exerciseView{ID: id, State: progress.StateAvailable})
		st.selected[id] = true
	}
	st.toggle("extra-a", true)
	h.PumpAndSettle()
	if !h.has("You can check at most 10 exercises at once.") {
		t.Error("no message about the limit")
	}
}

// stateOf returns the state of the worksheet screen.
func (h *harness) stateOf() *screenState {
	h.t.Helper()
	el := h.Element(gluttertest.ByType[*Screen]())
	st, ok := el.(interface{ State() m.State }).State().(*screenState)
	if !ok {
		h.t.Fatal("no worksheet state")
	}
	return st
}

func TestPromptAudioFollowsTheVolumeSetting(t *testing.T) {
	clock := audio.NewFakeClock(time.Date(2026, 10, 30, 12, 0, 0, 0, time.UTC))
	sink := audio.NewFakeSink(clock)
	h := pump(t, config{sink: func(context.Context) (audio.Sink, error) { return sink, nil }})
	// listen plays the prompt from the start for a while, stops it and returns
	// what the fake device took.
	listen := func() []float32 {
		h.tap(KeySpeakerPrefix + exShade)
		h.whileBusy("the Stop button", func() bool { return h.has("Stop") })
		clock.Advance(100 * time.Millisecond)
		got := sink.Played()
		h.tap(KeySpeakerPrefix + exShade)
		h.whileBusy("the Listen button", func() bool { return h.has("Listen") })
		return got
	}
	full := listen()
	loud := false
	for _, v := range full {
		loud = loud || v != 0
	}
	if len(full) == 0 || !loud {
		t.Fatalf("the prompt at full volume has %d samples and is silent: %v", len(full), loud)
	}

	tests := []struct {
		name   string
		volume int
		muted  bool
		factor float32
	}{
		{"half the slider is an eighth of the gain", 50, false, 0.125},
		{"zero is silence", 0, false, 0},
		{"muted is silence", 70, true, 0},
		{"unmuted comes back at the kept volume", 70, false, 0.343},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := h.Env.Settings.Update(context.Background(), func(s *settings.Settings) { s.Volume, s.Muted = tt.volume, tt.muted })
			if err != nil {
				t.Fatal(err)
			}
			got := listen()
			if len(got) != len(full) {
				t.Fatalf("the device took %d samples, want %d", len(got), len(full))
			}
			for i, v := range got {
				want := full[i] * tt.factor
				if v < want-1e-6 || v > want+1e-6 {
					t.Fatalf("sample %d = %v, want %v", i, v, want)
				}
			}
		})
	}
}

// finishedWith sets the two exercises of the first worksheet to the states.
// Only the first one has a limit of tries (three), so only it can be in
// needs_review; the second one has none and can only be passed.
func finishedWith(first, second progress.ItemState) func(p *progress.Progress) {
	return func(p *progress.Progress) {
		lessonDone(p)
		if first != "" {
			p.Exercises[exShade] = progress.ExerciseProgress{State: first, Attempts: 3}
		}
		if second != "" {
			p.Exercises[exName] = progress.ExerciseProgress{State: second, Attempts: 1}
		}
	}
}

func TestFinishedWorksheetShowsNextInsteadOfCheck(t *testing.T) {
	tests := []struct {
		name         string
		change       func(p *progress.Progress)
		wantFinished bool
	}{
		{"every exercise passed", finishedWith(progress.StatePassed, progress.StatePassed), true},
		{"one passed, one out of tries", finishedWith(progress.StateNeedsReview, progress.StatePassed), true},
		{"one exercise is still available", finishedWith(progress.StatePassed, ""), false},
		{"the one out of tries leaves the other available", finishedWith(progress.StateNeedsReview, ""), false},
		{"nothing done yet", lessonDone, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			h := pump(t, config{change: tt.change})
			h.PumpAndSettle()
			if got := h.HasKey(KeyNext); got != tt.wantFinished {
				t.Errorf("Next shown = %v, want %v", got, tt.wantFinished)
			}
			if got := h.HasKey(KeyCheck); got == tt.wantFinished {
				t.Errorf("Check my answers shown = %v, want %v", got, !tt.wantFinished)
			}
			if got := h.has("You finished this worksheet!"); got != tt.wantFinished {
				t.Errorf("the finished text shown = %v, want %v", got, tt.wantFinished)
			}
			if tt.wantFinished && (h.has("Check my answers") || h.has("Choose at least one exercise.")) {
				t.Error("the finished bar still shows the selection")
			}
			if tt.wantFinished && !h.has("Next") {
				t.Error("the button is not labelled Next")
			}
		})
	}
}

func TestFinishedWorksheetGreek(t *testing.T) {
	h := pump(t, config{locale: "el_GR.UTF-8", change: finishedWith(progress.StateNeedsReview, progress.StatePassed)})
	h.PumpAndSettle()
	for _, text := range []string{"Τελείωσες αυτό το φύλλο ασκήσεων!", "Επόμενο"} {
		if !h.has(text) {
			t.Errorf("the Greek finished worksheet does not show %q", text)
		}
	}
	h = pump(t, config{locale: "el_GR.UTF-8", change: finishedWith(progress.StatePassed, progress.StatePassed), edit: func(req *student.WorksheetRequest) { req.OpenNext = nil }})
	h.PumpAndSettle()
	if !h.has("Τέλος") {
		t.Error("the last worksheet does not say Τέλος")
	}
}

func TestNextOpensTheItemAfterTheWorksheet(t *testing.T) {
	tests := []struct {
		name   string
		taps   int
		change func(p *progress.Progress)
	}{
		{"one press", 1, finishedWith(progress.StatePassed, progress.StatePassed)},
		{"a double press calls it once", 2, finishedWith(progress.StateNeedsReview, progress.StatePassed)},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var calls int
			h := pump(t, config{change: tt.change, edit: func(req *student.WorksheetRequest) {
				req.OpenNext = func(m.BuildContext) { calls++ }
			}})
			h.PumpAndSettle()
			for range tt.taps {
				h.Tap(key(KeyNext))
				h.Pump()
			}
			if calls != 1 {
				t.Errorf("OpenNext was called %d times, want 1", calls)
			}
			if !h.has("Next") {
				t.Error("the button is not labelled Next")
			}
		})
	}
}

func TestNextOpensTheFollowingItemOfTheCassette(t *testing.T) {
	// The real request from the cassette screen: the lesson after the worksheet
	// opens (its player is a placeholder in these tests).
	h := pump(t, config{change: finishedWith(progress.StateNeedsReview, progress.StatePassed)})
	h.PumpAndSettle()
	h.Tap(key(KeyNext))
	h.WaitFor(t, "the next lesson", func() bool { return h.has(`The lesson "Adding fractions" will open here soon.`) })
	if h.HasKey(KeyNext) {
		t.Error("the worksheet is still on screen")
	}
}

func TestDoneGoesBackWhenTheWorksheetEndsTheCassette(t *testing.T) {
	tests := []struct {
		name string
		taps int
	}{
		{"one press", 1},
		{"a double press pops once", 2},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			h := pump(t, config{change: finishedWith(progress.StatePassed, progress.StatePassed), edit: func(req *student.WorksheetRequest) {
				req.OpenNext = nil
			}})
			h.PumpAndSettle()
			if !h.has("Done") {
				t.Fatal("the last worksheet does not say Done")
			}
			if h.has("Next") {
				t.Error("the last worksheet says Next")
			}
			for range tt.taps {
				h.Tap(key(KeyNext))
				h.Pump()
			}
			h.WaitFor(t, "the cassette screen", func() bool { return h.HasKey(student.KeyContinue) && !h.HasKey(KeyNext) })
			h.PumpAndSettle()
			// A second pop would have left the cassette screen for the shelf.
			if !h.HasKey(student.KeyContinue) {
				t.Error("the cassette screen is not on screen")
			}
		})
	}
}

func TestNextStopsThePromptAudio(t *testing.T) {
	sink := audio.NewFakeSink(audio.NewFakeClock(time.Date(2026, 10, 30, 12, 0, 0, 0, time.UTC)))
	h := pump(t, config{
		sink:   func(context.Context) (audio.Sink, error) { return sink, nil },
		change: finishedWith(progress.StatePassed, progress.StatePassed),
		edit:   func(req *student.WorksheetRequest) { req.OpenNext = func(m.BuildContext) {} },
	})
	h.tap(KeySpeakerPrefix + exShade)
	h.whileBusy("the Stop button", func() bool { return h.has("Stop") })
	h.tap(KeyNext)
	h.whileBusy("the sink to stop", func() bool {
		calls := sink.Calls()
		return len(calls) > 1 && calls[len(calls)-1] == "stop"
	})
}
