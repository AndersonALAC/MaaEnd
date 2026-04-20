package control

import (
	"testing"

	maa "github.com/MaaXYZ/maa-framework-go/v4"
)

type fakeControlJob struct {
	statuses []maa.Status
	index    int
}

func (j *fakeControlJob) Status() maa.Status {
	if len(j.statuses) == 0 {
		return maa.StatusInvalid
	}
	return j.statuses[j.index]
}

func (j *fakeControlJob) Wait() {
	if j.index < len(j.statuses)-1 {
		j.index++
	}
}

func TestEvaluateControlJobOutcome(t *testing.T) {
	testCases := []struct {
		name      string
		job       *fakeControlJob
		wantStage string
		wantOK    bool
		wantFinal maa.Status
	}{
		{
			name: "post failed immediately",
			job: &fakeControlJob{
				statuses: []maa.Status{maa.StatusFailure},
			},
			wantStage: controlJobStagePost,
			wantFinal: maa.StatusFailure,
		},
		{
			name: "wait failed after pending",
			job: &fakeControlJob{
				statuses: []maa.Status{maa.StatusPending, maa.StatusFailure},
			},
			wantStage: controlJobStageWait,
			wantFinal: maa.StatusFailure,
		},
		{
			name: "wait succeeds after pending",
			job: &fakeControlJob{
				statuses: []maa.Status{maa.StatusPending, maa.StatusSuccess},
			},
			wantOK:    true,
			wantFinal: maa.StatusSuccess,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			got := evaluateControlJob(tc.job)
			if got.OK != tc.wantOK {
				t.Fatalf("evaluateControlJob().OK = %v, want %v", got.OK, tc.wantOK)
			}
			if got.Stage != tc.wantStage {
				t.Fatalf("evaluateControlJob().Stage = %q, want %q", got.Stage, tc.wantStage)
			}
			if got.FinalStatus != tc.wantFinal {
				t.Fatalf("evaluateControlJob().FinalStatus = %v, want %v", got.FinalStatus, tc.wantFinal)
			}
		})
	}
}
