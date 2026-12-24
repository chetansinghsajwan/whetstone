package judge_test

import (
	"context"
	"testing"

	"github.com/chetansinghsajwan/whetstone/cli/internal/agent"
	"github.com/chetansinghsajwan/whetstone/cli/internal/judge"
)

func TestParseVerdict(t *testing.T) {
	tests := map[string]struct {
		text    string
		passed  bool
		reason  string
		wantErr bool
	}{
		"plain":      {`{"pass": true, "reason": "ok"}`, true, "ok", false},
		"fenced":     {"```json\n{\"pass\": false, \"reason\": \"no\"}\n```", false, "no", false},
		"prose":      {`Here you go: {"pass": true} thanks`, true, "", false},
		"no json":    {"it passes", false, "", true},
		"bad json":   {`{"pass": }`, false, "", true},
		"not a bool": {`{"pass": "yes"}`, false, "", true},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			passed, reason, err := judge.ParseVerdict(tc.text)

			if (err != nil) != tc.wantErr || passed != tc.passed || reason != tc.reason {
				t.Fatalf("ParseVerdict = %v, %q, %v", passed, reason, err)
			}
		})
	}
}

type fakeAgent struct {
	reply   string
	options agent.Options
}

func (f *fakeAgent) Run(_ context.Context, options agent.Options) (agent.Result, error) {
	f.options = options
	return agent.Result{Output: f.reply, CostUSD: 0.2}, nil
}

func TestGradeAsksTheModelWithNoToolsAndCountsItsCost(t *testing.T) {
	fake := &fakeAgent{reply: `{"pass": true, "reason": "fine"}`}

	verdict, err := judge.Grade(context.Background(), fake, "judge-model", "be short", "the task", "the answer")
	if err != nil {
		t.Fatal(err)
	}

	if !verdict.Passed || verdict.Reason != "fine" || verdict.CostUSD != 0.2 {
		t.Fatalf("verdict = %+v", verdict)
	}
	if fake.options.Model != "judge-model" || len(fake.options.Tools) != 0 {
		t.Fatalf("options = %+v", fake.options)
	}
}

func TestAReplyThatIsNotJSONIsAFailNotAnError(t *testing.T) {
	verdict, err := judge.Grade(context.Background(), &fakeAgent{reply: "maybe"}, "m", "r", "t", "a")
	if err != nil {
		t.Fatal(err)
	}

	if verdict.Passed || verdict.Reason == "" || verdict.CostUSD != 0.2 {
		t.Fatalf("verdict = %+v", verdict)
	}
}
