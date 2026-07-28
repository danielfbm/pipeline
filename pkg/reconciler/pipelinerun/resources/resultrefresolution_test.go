/*
Copyright 2023 The Tekton Authors

Licensed under the Apache License, Version 2.0 (the "License");
you may not use this file except in compliance with the License.
You may obtain a copy of the License at

    http://www.apache.org/licenses/LICENSE-2.0

Unless required by applicable law or agreed to in writing, software
distributed under the License is distributed on an "AS IS" BASIS,
WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
See the License for the specific language governing permissions and
limitations under the License.
*/

package resources

import (
	"strings"
	"testing"

	"github.com/google/go-cmp/cmp"
	"github.com/google/go-cmp/cmp/cmpopts"
	v1 "github.com/tektoncd/pipeline/pkg/apis/pipeline/v1"
	"github.com/tektoncd/pipeline/pkg/apis/pipeline/v1beta1"
	"github.com/tektoncd/pipeline/test/diff"
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/selection"
	"knative.dev/pkg/apis"
	duckv1 "knative.dev/pkg/apis/duck/v1"
)

var (
	successCondition = apis.Condition{
		Type:   apis.ConditionSucceeded,
		Status: corev1.ConditionTrue,
	}
	failedCondition = apis.Condition{
		Type:   apis.ConditionSucceeded,
		Status: corev1.ConditionFalse,
	}
	idx1 = 1
	idx2 = 2
)

var pipelineRunState = PipelineRunState{{
	TaskRunNames: []string{"aTaskRun"},
	TaskRuns: []*v1.TaskRun{{
		ObjectMeta: metav1.ObjectMeta{
			Name: "aTaskRun",
		},
		Status: v1.TaskRunStatus{
			Status: duckv1.Status{
				Conditions: duckv1.Conditions{successCondition},
			},
			TaskRunStatusFields: v1.TaskRunStatusFields{
				Results: []v1.TaskRunResult{{
					Name:  "aResult",
					Value: *v1.NewStructuredValues("aResultValue"),
				}},
			},
		},
	}},
	PipelineTask: &v1.PipelineTask{
		Name:    "aTask",
		TaskRef: &v1.TaskRef{Name: "aTask"},
	},
}, {
	PipelineTask: &v1.PipelineTask{
		Name:    "bTask",
		TaskRef: &v1.TaskRef{Name: "bTask"},
		Params: []v1.Param{{
			Name:  "bParam",
			Value: *v1.NewStructuredValues("$(tasks.aTask.results.aResult)"),
		}},
	},
}, {
	PipelineTask: &v1.PipelineTask{
		Name:    "bTask",
		TaskRef: &v1.TaskRef{Name: "bTask"},
		When: []v1.WhenExpression{{
			Input:    "$(tasks.aTask.results.aResult)",
			Operator: selection.In,
			Values:   []string{"$(tasks.aTask.results.aResult)"},
		}},
	},
}, {
	PipelineTask: &v1.PipelineTask{
		Name:    "bTask",
		TaskRef: &v1.TaskRef{Name: "bTask"},
		When: []v1.WhenExpression{{
			Input:    "$(tasks.aTask.results.missingResult)",
			Operator: selection.In,
			Values:   []string{"$(tasks.aTask.results.missingResult)"},
		}},
	},
}, {
	PipelineTask: &v1.PipelineTask{
		Name:    "bTask",
		TaskRef: &v1.TaskRef{Name: "bTask"},
		Params: []v1.Param{{
			Name:  "bParam",
			Value: *v1.NewStructuredValues("$(tasks.aTask.results.missingResult)"),
		}},
	},
}, {
	CustomTask:     true,
	CustomRunNames: []string{"aRun"},
	CustomRuns: []*v1beta1.CustomRun{{
		ObjectMeta: metav1.ObjectMeta{Name: "aRun"},
		Status: v1beta1.CustomRunStatus{
			Status: duckv1.Status{
				Conditions: []apis.Condition{successCondition},
			},
			CustomRunStatusFields: v1beta1.CustomRunStatusFields{
				Results: []v1beta1.CustomRunResult{{
					Name:  "aResult",
					Value: "aResultValue",
				}},
			},
		},
	}},
	PipelineTask: &v1.PipelineTask{
		Name:    "aCustomPipelineTask",
		TaskRef: &v1.TaskRef{APIVersion: "example.dev/v0", Kind: "Example", Name: "aTask"},
	},
}, {
	PipelineTask: &v1.PipelineTask{
		Name:    "bTask",
		TaskRef: &v1.TaskRef{Name: "bTask"},
		Params: []v1.Param{{
			Name:  "bParam",
			Value: *v1.NewStructuredValues("$(tasks.aCustomPipelineTask.results.aResult)"),
		}},
	},
}, {
	TaskRunNames: []string{"cTaskRun"},
	TaskRuns: []*v1.TaskRun{{
		ObjectMeta: metav1.ObjectMeta{
			Name: "cTaskRun",
		},
		Status: v1.TaskRunStatus{
			Status: duckv1.Status{
				Conditions: duckv1.Conditions{successCondition},
			},
			TaskRunStatusFields: v1.TaskRunStatusFields{
				Results: []v1.TaskRunResult{{
					Name:  "cResult",
					Value: *v1.NewStructuredValues("arrayResultOne", "arrayResultTwo"),
				}},
			},
		},
	}},
	PipelineTask: &v1.PipelineTask{
		Name:    "cTask",
		TaskRef: &v1.TaskRef{Name: "cTask"},
		Params: []v1.Param{{
			Name:  "cParam",
			Value: *v1.NewStructuredValues("$(tasks.cTask.results.cResult[1])"),
		}},
	},
}, {
	TaskRunNames: []string{"dTaskRun"},
	TaskRuns: []*v1.TaskRun{{
		ObjectMeta: metav1.ObjectMeta{
			Name: "dTaskRun",
		},
		Status: v1.TaskRunStatus{
			Status: duckv1.Status{
				Conditions: duckv1.Conditions{successCondition},
			},
			TaskRunStatusFields: v1.TaskRunStatusFields{
				Results: []v1.TaskRunResult{{
					Name:  "dResult",
					Value: *v1.NewStructuredValues("arrayResultOne", "arrayResultTwo"),
				}},
			},
		},
	}},
	PipelineTask: &v1.PipelineTask{
		Name:    "dTask",
		TaskRef: &v1.TaskRef{Name: "dTask"},
		Params: []v1.Param{{
			Name:  "dParam",
			Value: *v1.NewStructuredValues("$(tasks.dTask.results.dResult[3])"),
		}},
	},
}, {
	TaskRunNames: []string{"eTaskRun"},
	TaskRuns: []*v1.TaskRun{{
		ObjectMeta: metav1.ObjectMeta{Name: "eTaskRun"},
		Status: v1.TaskRunStatus{
			Status: duckv1.Status{
				Conditions: duckv1.Conditions{failedCondition},
			},
			TaskRunStatusFields: v1.TaskRunStatusFields{
				Results: []v1.TaskRunResult{{
					Name:  "eResult",
					Value: *v1.NewStructuredValues("eResultValue"),
				}},
			},
		},
	}},
	PipelineTask: &v1.PipelineTask{
		Name:    "eTask",
		TaskRef: &v1.TaskRef{Name: "eTask"},
	},
}, {
	PipelineTask: &v1.PipelineTask{
		Name:    "fTask",
		TaskRef: &v1.TaskRef{Name: "fTask"},
		Params: v1.Params{{
			Name:  "fParam",
			Value: *v1.NewStructuredValues("$(tasks.eTask.results.eResult)"),
		}},
	},
}, {
	PipelineTask: &v1.PipelineTask{
		Name:    "gTask",
		TaskRef: &v1.TaskRef{Name: "gTask"},
		Matrix: &v1.Matrix{
			Params: v1.Params{{
				Name:  "dResults",
				Value: *v1.NewStructuredValues("$(tasks.dTask.results.dResult[*])"),
			}, {
				Name:  "cResults",
				Value: *v1.NewStructuredValues("$(tasks.cTask.results.cResult[*])"),
			}},
		},
	},
}, {
	CustomTask: true,
	PipelineTask: &v1.PipelineTask{
		Name:    "hTask",
		TaskRef: &v1.TaskRef{Name: "hTask"},
		Matrix: &v1.Matrix{
			Params: v1.Params{{
				Name:  "aResult",
				Value: *v1.NewStructuredValues("$(tasks.aCustomPipelineTask.results.aResult)"),
			}},
		},
	},
}, {
	PipelineTask: &v1.PipelineTask{
		Name:    "iTask",
		TaskRef: &v1.TaskRef{Name: "iTask"},
		Matrix: &v1.Matrix{
			Params: v1.Params{{
				Name:  "iDoNotExist",
				Value: *v1.NewStructuredValues("$(tasks.dTask.results.iDoNotExist[*])"),
			}},
		},
	},
}, {
	CustomTask: true,
	PipelineTask: &v1.PipelineTask{
		Name:    "jTask",
		TaskRef: &v1.TaskRef{Name: "jTask"},
		Matrix: &v1.Matrix{
			Params: v1.Params{{
				Name:  "iDoNotExist",
				Value: *v1.NewStructuredValues("$(tasks.aCustomPipelineTask.results.iDoNotExist)"),
			}},
		},
	},
}, {
	TaskRunNames: []string{"kTaskRun"},
	TaskRuns: []*v1.TaskRun{{
		ObjectMeta: metav1.ObjectMeta{
			Name: "kTaskRun-0",
		},
		Status: v1.TaskRunStatus{
			Status: duckv1.Status{
				Conditions: duckv1.Conditions{successCondition},
			},
			TaskRunStatusFields: v1.TaskRunStatusFields{
				Results: []v1.TaskRunResult{{
					Name:  "IMAGE-DIGEST",
					Value: *v1.NewStructuredValues("123"),
				}},
			},
		},
	}, {
		ObjectMeta: metav1.ObjectMeta{
			Name: "kTaskRun-1",
		},
		Status: v1.TaskRunStatus{
			Status: duckv1.Status{
				Conditions: duckv1.Conditions{successCondition},
			},
			TaskRunStatusFields: v1.TaskRunStatusFields{
				Results: []v1.TaskRunResult{{
					Name:  "IMAGE-DIGEST",
					Value: *v1.NewStructuredValues("345"),
				}},
			},
		},
	}},
	PipelineTask: &v1.PipelineTask{
		Name:    "kTask",
		TaskRef: &v1.TaskRef{Name: "kTask"},
		Matrix: &v1.Matrix{
			Include: v1.IncludeParamsList{{
				Name: "build-1",
				Params: v1.Params{{
					Name:  "NAME",
					Value: *v1.NewStructuredValues("image-1"),
				}, {
					Name:  "DOCKERFILE",
					Value: *v1.NewStructuredValues("path/to/Dockerfile1"),
				}},
			}, {
				Name: "build-2",
				Params: v1.Params{{
					Name:  "NAME",
					Value: *v1.NewStructuredValues("image-2"),
				}, {
					Name:  "DOCKERFILE",
					Value: *v1.NewStructuredValues("path/to/Dockerfile2"),
				}},
			}},
		},
	},
}, {
	PipelineTask: &v1.PipelineTask{
		Name:    "hTask",
		TaskRef: &v1.TaskRef{Name: "hTask"},
		Params: v1.Params{{
			Name:  "image-digest",
			Value: *v1.NewStructuredValues("$(tasks.kTask.results.IMAGE-DIGEST)[*]"),
		}},
	},
}, {
	PipelineTask: &v1.PipelineTask{
		Name:    "iTask",
		TaskRef: &v1.TaskRef{Name: "iTask"},
		Params: v1.Params{{
			Name:  "image-digest",
			Value: *v1.NewStructuredValues("$(tasks.kTask.results.I-DO-NOT-EXIST)[*]"),
		}},
	},
}, {
	TaskRunNames: []string{"lTaskRun"},
	TaskRuns:     []*v1.TaskRun{},
	PipelineTask: &v1.PipelineTask{
		Name:    "lTask",
		TaskRef: &v1.TaskRef{Name: "lTask"},
		Params: []v1.Param{{
			Name:  "jParam",
			Value: *v1.NewStructuredValues("$(tasks.does-not-exist.results.some-result)"),
		}},
	},
}, {
	TaskRunNames: []string{"mTaskRun"},
	TaskRuns:     []*v1.TaskRun{},
	PipelineTask: &v1.PipelineTask{
		Name:    "mTask",
		TaskRef: &v1.TaskRef{Name: "mTask"},
		Params: []v1.Param{{
			Name:  "mParam",
			Value: *v1.NewStructuredValues("$(tasks.lTask.results.aResult)"),
		}},
	},
}, {
	TaskRunNames: []string{"nTaskRun"},
	TaskRuns: []*v1.TaskRun{{
		ObjectMeta: metav1.ObjectMeta{
			Name: "nTaskRun",
		},
		Status: v1.TaskRunStatus{
			Status: duckv1.Status{
				Conditions: duckv1.Conditions{successCondition},
			},
			TaskRunStatusFields: v1.TaskRunStatusFields{
				Results: []v1.TaskRunResult{{
					Name:  "nResult",
					Value: *v1.NewStructuredValues("one"),
				}},
			},
		},
	}},
	PipelineTask: &v1.PipelineTask{
		Name:    "nTask",
		TaskRef: &v1.TaskRef{Name: "nTask"},
		Matrix: &v1.Matrix{
			Include: v1.IncludeParamsList{v1.IncludeParams{}},
		},
	},
}, {
	TaskRunNames: []string{"oTaskRun"},
	TaskRuns:     []*v1.TaskRun{},
	PipelineTask: &v1.PipelineTask{
		Name:    "oTask",
		TaskRef: &v1.TaskRef{Name: "oTask"},
		Params: []v1.Param{{
			Name:  "oParam",
			Value: *v1.NewStructuredValues("$(tasks.nTask.results.nResult)"),
		}},
	},
}}

func TestResolveResultRefs(t *testing.T) {
	for _, tt := range []struct {
		name             string
		pipelineRunState PipelineRunState
		targets          PipelineRunState
		want             ResolvedResultRefs
		wantErr          bool
		wantPt           string
	}{{
		name:             "Test successful result references resolution - params",
		pipelineRunState: pipelineRunState,
		targets: PipelineRunState{
			pipelineRunState[1],
		},
		want: ResolvedResultRefs{{
			Value: *v1.NewStructuredValues("aResultValue"),
			ResultReference: v1.ResultRef{
				PipelineTask: "aTask",
				Result:       "aResult",
			},
			FromTaskRun: "aTaskRun",
		}},
		wantErr: false,
	}, {
		name:             "Test successful array result references - array indexing",
		pipelineRunState: pipelineRunState,
		targets: PipelineRunState{
			pipelineRunState[7],
		},
		want: ResolvedResultRefs{{
			Value: *v1.NewStructuredValues("arrayResultOne", "arrayResultTwo"),
			ResultReference: v1.ResultRef{
				PipelineTask: "cTask",
				Result:       "cResult",
				ResultsIndex: &idx1,
			},
			FromTaskRun: "cTaskRun",
		}},
		wantErr: false,
	}, {
		name:             "Test successful matrix array result references resolution - whole array references",
		pipelineRunState: pipelineRunState,
		targets: PipelineRunState{
			pipelineRunState[11],
		},
		want: ResolvedResultRefs{{
			Value: *v1.NewStructuredValues("arrayResultOne", "arrayResultTwo"),
			ResultReference: v1.ResultRef{
				PipelineTask: "cTask",
				Result:       "cResult",
			},
			FromTaskRun: "cTaskRun",
		}, {
			Value: *v1.NewStructuredValues("arrayResultOne", "arrayResultTwo"),
			ResultReference: v1.ResultRef{
				PipelineTask: "dTask",
				Result:       "dResult",
			},
			FromTaskRun: "dTaskRun",
		}},
		wantErr: false,
	}, {
		name:             "Test successful matrix result references resolution - customrun",
		pipelineRunState: pipelineRunState,
		targets: PipelineRunState{
			pipelineRunState[12],
		},
		want: ResolvedResultRefs{{
			Value: *v1.NewStructuredValues("aResultValue"),
			ResultReference: v1.ResultRef{
				PipelineTask: "aCustomPipelineTask",
				Result:       "aResult",
			},
			FromRun: "aRun",
		}},
		wantErr: false,
	}, {
		name:             "Test unsuccessful matrix array result references resolution",
		pipelineRunState: pipelineRunState,
		targets: PipelineRunState{
			pipelineRunState[13],
		},
		want:    nil,
		wantErr: true,
		wantPt:  "dTask",
	}, {
		name:             "Test unsuccessful matrix array result references resolution custom run",
		pipelineRunState: pipelineRunState,
		targets: PipelineRunState{
			pipelineRunState[14],
		},
		want:    nil,
		wantErr: true,
		wantPt:  "aCustomPipelineTask",
	}, {
		name:             "Test successful result references resolution - when expressions",
		pipelineRunState: pipelineRunState,
		targets: PipelineRunState{
			pipelineRunState[2],
		},
		want: ResolvedResultRefs{{
			Value: *v1.NewStructuredValues("aResultValue"),
			ResultReference: v1.ResultRef{
				PipelineTask: "aTask",
				Result:       "aResult",
			},
			FromTaskRun: "aTaskRun",
		}},
		wantErr: false,
	}, {
		name:             "Test successful result references resolution non result references",
		pipelineRunState: pipelineRunState,
		targets: PipelineRunState{
			pipelineRunState[0],
		},
		want:    nil,
		wantErr: false,
	}, {
		name:             "Test unsuccessful result references resolution - when expression",
		pipelineRunState: pipelineRunState,
		targets: PipelineRunState{
			pipelineRunState[3],
		},
		want:    nil,
		wantErr: true,
		wantPt:  "aTask",
	}, {
		name:             "Test unsuccessful result references resolution - params",
		pipelineRunState: pipelineRunState,
		targets: PipelineRunState{
			pipelineRunState[4],
		},
		want:    nil,
		wantErr: true,
		wantPt:  "aTask",
	}, {
		name:             "Test successful result references resolution - params - Run",
		pipelineRunState: pipelineRunState,
		targets: PipelineRunState{
			pipelineRunState[6],
		},
		want: ResolvedResultRefs{{
			Value: *v1.NewStructuredValues("aResultValue"),
			ResultReference: v1.ResultRef{
				PipelineTask: "aCustomPipelineTask",
				Result:       "aResult",
			},
			FromRun: "aRun",
		}},
		wantErr: false,
	}, {
		name:             "Test successful result references resolution - params - failed taskrun",
		pipelineRunState: pipelineRunState,
		targets: PipelineRunState{
			pipelineRunState[10],
		},
		want: ResolvedResultRefs{{
			Value: *v1.NewStructuredValues("eResultValue"),
			ResultReference: v1.ResultRef{
				PipelineTask: "eTask",
				Result:       "eResult",
			},
			FromTaskRun: "eTaskRun",
		}},
	}, {
		name:             "Test successful result references matrix emitting results",
		pipelineRunState: pipelineRunState,
		targets: PipelineRunState{
			pipelineRunState[16],
		},
		want: ResolvedResultRefs{{
			Value: *v1.NewStructuredValues("123", "345"),
			ResultReference: v1.ResultRef{
				PipelineTask: "kTask",
				Result:       "IMAGE-DIGEST",
			},
			FromTaskRun: "kTaskRun-1",
		}},
	}, {
		name:             "Test unsuccessful result references matrix emitting results",
		pipelineRunState: pipelineRunState,
		targets: PipelineRunState{
			pipelineRunState[17],
		},
		wantPt:  "kTask",
		wantErr: true,
	}, {
		name:             "Test result lookup single element matrix",
		pipelineRunState: pipelineRunState,
		targets: PipelineRunState{
			pipelineRunState[21],
		},
		want: ResolvedResultRefs{{
			Value: v1.ParamValue{
				Type:     v1.ParamTypeArray,
				ArrayVal: []string{"one"},
			},
			ResultReference: v1.ResultRef{
				PipelineTask: "nTask",
				Result:       "nResult",
			},
			FromTaskRun: "nTaskRun",
		}},
	}} {
		t.Run(tt.name, func(t *testing.T) {
			got, pt, err := ResolveResultRefs(tt.pipelineRunState, tt.targets)
			if (err != nil) != tt.wantErr {
				t.Errorf("ResolveResultRefs() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if d := cmp.Diff(tt.want, got, cmpopts.SortSlices(lessResolvedResultRefs)); d != "" {
				t.Fatalf("ResolveResultRef %s", diff.PrintWantGot(d))
			}
			if d := cmp.Diff(tt.wantPt, pt); d != "" {
				t.Fatalf("ResolvedPipelineTask %s", diff.PrintWantGot(d))
			}
		})
	}
}

func TestResolveResultRef(t *testing.T) {
	for _, tt := range []struct {
		name             string
		pipelineRunState PipelineRunState
		target           *ResolvedPipelineTask
		want             ResolvedResultRefs
		wantErr          bool
		wantPt           string
	}{{
		name:             "Test successful result references resolution - params",
		pipelineRunState: pipelineRunState,
		target:           pipelineRunState[1],
		want: ResolvedResultRefs{{
			Value: *v1.NewStructuredValues("aResultValue"),
			ResultReference: v1.ResultRef{
				PipelineTask: "aTask",
				Result:       "aResult",
			},
			FromTaskRun: "aTaskRun",
		}},
		wantErr: false,
	}, {
		name:             "Test successful result references resolution - when expressions",
		pipelineRunState: pipelineRunState,
		target:           pipelineRunState[2],
		want: ResolvedResultRefs{{
			Value: *v1.NewStructuredValues("aResultValue"),
			ResultReference: v1.ResultRef{
				PipelineTask: "aTask",
				Result:       "aResult",
			},
			FromTaskRun: "aTaskRun",
		}},
		wantErr: false,
	}, {
		name:             "Test successful result references resolution non result references",
		pipelineRunState: pipelineRunState,
		target:           pipelineRunState[0],
		want:             nil,
		wantErr:          false,
	}, {
		name:             "Test unsuccessful result references resolution - when expression",
		pipelineRunState: pipelineRunState,
		target:           pipelineRunState[3],
		want:             nil,
		wantErr:          true,
		wantPt:           "aTask",
	}, {
		name:             "Test unsuccessful result references resolution - params",
		pipelineRunState: pipelineRunState,
		target:           pipelineRunState[4],
		want:             nil,
		wantErr:          true,
		wantPt:           "aTask",
	}, {
		name:             "Test successful result references resolution - params - Run",
		pipelineRunState: pipelineRunState,
		target:           pipelineRunState[6],
		want: ResolvedResultRefs{{
			Value: *v1.NewStructuredValues("aResultValue"),
			ResultReference: v1.ResultRef{
				PipelineTask: "aCustomPipelineTask",
				Result:       "aResult",
			},
			FromRun: "aRun",
		}},
		wantErr: false,
	}} {
		t.Run(tt.name, func(t *testing.T) {
			got, pt, err := ResolveResultRef(tt.pipelineRunState, tt.target)
			if (err != nil) != tt.wantErr {
				t.Errorf("ResolveResultRefs() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if d := cmp.Diff(tt.want, got, cmpopts.SortSlices(lessResolvedResultRefs)); d != "" {
				t.Fatalf("ResolveResultRef %s", diff.PrintWantGot(d))
			}
			if d := cmp.Diff(tt.wantPt, pt); d != "" {
				t.Fatalf("ResolvedPipelineTask %s", diff.PrintWantGot(d))
			}
		})
	}
}

// resolvedResultRefOrigin returns the name of the run a result was resolved from,
// whichever kind of run produced it. Exactly one of the three is set.
func resolvedResultRefOrigin(r *ResolvedResultRef) string {
	switch {
	case r.FromTaskRun != "":
		return r.FromTaskRun
	case r.FromRun != "":
		return r.FromRun
	default:
		return r.FromPipelineRun
	}
}

func lessResolvedResultRefs(i, j *ResolvedResultRef) bool {
	fromI, fromJ := resolvedResultRefOrigin(i), resolvedResultRefOrigin(j)
	if fromI != fromJ {
		return strings.Compare(fromI, fromJ) < 0
	}
	// Several results can come from the same run, so break ties on the result name.
	// Without this the sort is not total: two refs from the same run keep their input
	// order, making the comparison depend on the order the want slice happens to use.
	return strings.Compare(i.ResultReference.Result, j.ResultReference.Result) < 0
}

func TestCheckMissingResultReferences(t *testing.T) {
	for _, tt := range []struct {
		name             string
		pipelineRunState PipelineRunState
		targets          PipelineRunState
		wantErr          string
	}{{
		name:             "Valid: successful result references resolution - params",
		pipelineRunState: pipelineRunState,
		targets: PipelineRunState{
			pipelineRunState[1],
		},
	}, {
		name:             "Valid: Test successful array result references resolution - params",
		pipelineRunState: pipelineRunState,
		targets: PipelineRunState{
			pipelineRunState[7],
		},
	}, {
		name:             "Valid: Test successful result references resolution - when expressions",
		pipelineRunState: pipelineRunState,
		targets: PipelineRunState{
			pipelineRunState[2],
		},
	}, {
		name:             "Invalid: Test unsuccessful result references resolution - when expression",
		pipelineRunState: pipelineRunState,
		targets: PipelineRunState{
			pipelineRunState[3],
		},
		wantErr: `task "aTask" completed successfully but did not emit the result "missingResult", which is referenced by task "bTask"`,
	}, {
		name:             "Test unsuccessful result references resolution - params",
		pipelineRunState: pipelineRunState,
		targets: PipelineRunState{
			pipelineRunState[4],
		},
		wantErr: `task "aTask" completed successfully but did not emit the result "missingResult", which is referenced by task "bTask"`,
	}, {
		name:             "Valid: Test successful result references resolution - params - Run",
		pipelineRunState: pipelineRunState,
		targets: PipelineRunState{
			pipelineRunState[6],
		},
	}, {
		name:             "Valid: Test successful result references resolution non result references",
		pipelineRunState: pipelineRunState,
		targets: PipelineRunState{
			pipelineRunState[0],
		},
	}, {
		name:             "Valid: Test successful result references resolution - params - failed taskrun",
		pipelineRunState: pipelineRunState,
		targets: PipelineRunState{
			pipelineRunState[10],
		},
	}, {
		name:             "Valid: Test successful result references resolution - matrix - whole array replacements",
		pipelineRunState: pipelineRunState,
		targets: PipelineRunState{
			pipelineRunState[11],
		},
	}, {
		name:             "Valid: Test successful result references resolution - matrix custom task - string replacements",
		pipelineRunState: pipelineRunState,
		targets: PipelineRunState{
			pipelineRunState[12],
		},
	}, {
		name:             "Invalid: Test result references resolution - matrix - missing references to whole array replacements",
		pipelineRunState: pipelineRunState,
		targets: PipelineRunState{
			pipelineRunState[13],
		},
		wantErr: `task "dTask" completed successfully but did not emit the result "iDoNotExist", which is referenced by task "iTask"`,
	}, {
		name:             "Invalid: Test result references resolution - matrix custom task - missing references to string replacements",
		pipelineRunState: pipelineRunState,
		targets: PipelineRunState{
			pipelineRunState[14],
		},
		wantErr: `task "aCustomPipelineTask" completed successfully but did not emit the result "iDoNotExist", which is referenced by task "jTask"`,
	}, {
		name:             "Invalid: Test result references where ref does not exist in pipelineRunState map",
		pipelineRunState: pipelineRunState,
		targets: PipelineRunState{
			pipelineRunState[18],
		},
		wantErr: "Result reference error: Could not find ref \"does-not-exist\" in internal pipelineRunState",
	}, {
		name:             "Invalid: Test result references where referencedPipelineTask has no TaskRuns",
		pipelineRunState: pipelineRunState,
		targets: PipelineRunState{
			pipelineRunState[19],
		},
		wantErr: "Result reference error: Internal result ref \"lTask\" has zero-length TaskRuns",
	}} {
		t.Run(tt.name, func(t *testing.T) {
			var err error
			for _, target := range tt.targets {
				tmpErr := CheckMissingResultReferences(tt.pipelineRunState, target)
				if tmpErr != nil {
					err = tmpErr
				}
			}
			if (err != nil) && err.Error() != tt.wantErr {
				t.Errorf("CheckMissingResultReferences() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if err == nil && tt.wantErr != "" {
				t.Fatalf("Expecting error %v, but did not get an error", tt.wantErr)
			}
		})
	}
}

// TestCheckMissingResultReferences_UninitializedResults tests the specific scenario
// described in https://github.com/tektoncd/pipeline/issues/9527: when a completed
// (successful) task doesn't emit a result that downstream tasks reference, the error
// message should clearly indicate which result was missing and from which task.
func TestCheckMissingResultReferences_UninitializedResults(t *testing.T) {
	for _, tt := range []struct {
		name             string
		pipelineRunState PipelineRunState
		target           *ResolvedPipelineTask
		wantErr          string
	}{{
		name: "successful task missing referenced result produces clear error",
		pipelineRunState: PipelineRunState{{
			TaskRunNames: []string{"producer-taskrun"},
			TaskRuns: []*v1.TaskRun{{
				ObjectMeta: metav1.ObjectMeta{Name: "producer-taskrun"},
				Status: v1.TaskRunStatus{
					Status: duckv1.Status{
						Conditions: duckv1.Conditions{successCondition},
					},
					TaskRunStatusFields: v1.TaskRunStatusFields{
						// Task succeeded but didn't emit "expected-result"
						Results: []v1.TaskRunResult{},
					},
				},
			}},
			PipelineTask: &v1.PipelineTask{
				Name:    "producer",
				TaskRef: &v1.TaskRef{Name: "producer-task"},
			},
		}},
		target: &ResolvedPipelineTask{
			PipelineTask: &v1.PipelineTask{
				Name:    "consumer",
				TaskRef: &v1.TaskRef{Name: "consumer-task"},
				Params: []v1.Param{{
					Name:  "input",
					Value: *v1.NewStructuredValues("$(tasks.producer.results.expected-result)"),
				}},
			},
		},
		wantErr: `task "producer" completed successfully but did not emit the result "expected-result", which is referenced by task "consumer"`,
	}, {
		name: "failed task missing referenced result uses original error",
		pipelineRunState: PipelineRunState{{
			TaskRunNames: []string{"producer-taskrun"},
			TaskRuns: []*v1.TaskRun{{
				ObjectMeta: metav1.ObjectMeta{Name: "producer-taskrun"},
				Status: v1.TaskRunStatus{
					Status: duckv1.Status{
						Conditions: duckv1.Conditions{failedCondition},
					},
					TaskRunStatusFields: v1.TaskRunStatusFields{
						Results: []v1.TaskRunResult{},
					},
				},
			}},
			PipelineTask: &v1.PipelineTask{
				Name:    "producer",
				TaskRef: &v1.TaskRef{Name: "producer-task"},
			},
		}},
		target: &ResolvedPipelineTask{
			PipelineTask: &v1.PipelineTask{
				Name:    "consumer",
				TaskRef: &v1.TaskRef{Name: "consumer-task"},
				Params: []v1.Param{{
					Name:  "input",
					Value: *v1.NewStructuredValues("$(tasks.producer.results.expected-result)"),
				}},
			},
		},
		// Failed tasks use the original ErrInvalidTaskResultReference message
		wantErr: "Invalid task result reference: Could not find result with name expected-result for pipeline task producer",
	}, {
		name: "successful task with result present does not error",
		pipelineRunState: PipelineRunState{{
			TaskRunNames: []string{"producer-taskrun"},
			TaskRuns: []*v1.TaskRun{{
				ObjectMeta: metav1.ObjectMeta{Name: "producer-taskrun"},
				Status: v1.TaskRunStatus{
					Status: duckv1.Status{
						Conditions: duckv1.Conditions{successCondition},
					},
					TaskRunStatusFields: v1.TaskRunStatusFields{
						Results: []v1.TaskRunResult{{
							Name:  "expected-result",
							Value: *v1.NewStructuredValues("some-value"),
						}},
					},
				},
			}},
			PipelineTask: &v1.PipelineTask{
				Name:    "producer",
				TaskRef: &v1.TaskRef{Name: "producer-task"},
			},
		}},
		target: &ResolvedPipelineTask{
			PipelineTask: &v1.PipelineTask{
				Name:    "consumer",
				TaskRef: &v1.TaskRef{Name: "consumer-task"},
				Params: []v1.Param{{
					Name:  "input",
					Value: *v1.NewStructuredValues("$(tasks.producer.results.expected-result)"),
				}},
			},
		},
		wantErr: "",
	}, {
		name: "successful custom task missing referenced result produces clear error",
		pipelineRunState: PipelineRunState{{
			CustomTask:     true,
			CustomRunNames: []string{"producer-run"},
			CustomRuns: []*v1beta1.CustomRun{{
				ObjectMeta: metav1.ObjectMeta{Name: "producer-run"},
				Status: v1beta1.CustomRunStatus{
					Status: duckv1.Status{
						Conditions: []apis.Condition{successCondition},
					},
					CustomRunStatusFields: v1beta1.CustomRunStatusFields{
						Results: []v1beta1.CustomRunResult{},
					},
				},
			}},
			PipelineTask: &v1.PipelineTask{
				Name:    "custom-producer",
				TaskRef: &v1.TaskRef{APIVersion: "example.dev/v0", Kind: "Example", Name: "custom-task"},
			},
		}},
		target: &ResolvedPipelineTask{
			PipelineTask: &v1.PipelineTask{
				Name:    "consumer",
				TaskRef: &v1.TaskRef{Name: "consumer-task"},
				Params: []v1.Param{{
					Name:  "input",
					Value: *v1.NewStructuredValues("$(tasks.custom-producer.results.custom-result)"),
				}},
			},
		},
		wantErr: `task "custom-producer" completed successfully but did not emit the result "custom-result", which is referenced by task "consumer"`,
	}, {
		name: "successful task with partial results - only missing result errors",
		pipelineRunState: PipelineRunState{{
			TaskRunNames: []string{"producer-taskrun"},
			TaskRuns: []*v1.TaskRun{{
				ObjectMeta: metav1.ObjectMeta{Name: "producer-taskrun"},
				Status: v1.TaskRunStatus{
					Status: duckv1.Status{
						Conditions: duckv1.Conditions{successCondition},
					},
					TaskRunStatusFields: v1.TaskRunStatusFields{
						Results: []v1.TaskRunResult{{
							Name:  "result-a",
							Value: *v1.NewStructuredValues("value-a"),
						}},
					},
				},
			}},
			PipelineTask: &v1.PipelineTask{
				Name:    "producer",
				TaskRef: &v1.TaskRef{Name: "producer-task"},
			},
		}},
		target: &ResolvedPipelineTask{
			PipelineTask: &v1.PipelineTask{
				Name:    "consumer",
				TaskRef: &v1.TaskRef{Name: "consumer-task"},
				Params: []v1.Param{{
					Name:  "input-a",
					Value: *v1.NewStructuredValues("$(tasks.producer.results.result-a)"),
				}, {
					Name:  "input-b",
					Value: *v1.NewStructuredValues("$(tasks.producer.results.result-b)"),
				}},
			},
		},
		wantErr: `task "producer" completed successfully but did not emit the result "result-b", which is referenced by task "consumer"`,
	}, {
		name: "zero-length TaskRuns still produces original error",
		pipelineRunState: PipelineRunState{{
			TaskRunNames: []string{"producer-taskrun"},
			TaskRuns:     []*v1.TaskRun{},
			PipelineTask: &v1.PipelineTask{
				Name:    "producer",
				TaskRef: &v1.TaskRef{Name: "producer-task"},
			},
		}},
		target: &ResolvedPipelineTask{
			PipelineTask: &v1.PipelineTask{
				Name:    "consumer",
				TaskRef: &v1.TaskRef{Name: "consumer-task"},
				Params: []v1.Param{{
					Name:  "input",
					Value: *v1.NewStructuredValues("$(tasks.producer.results.some-result)"),
				}},
			},
		},
		wantErr: `Result reference error: Internal result ref "producer" has zero-length TaskRuns`,
	}} {
		t.Run(tt.name, func(t *testing.T) {
			err := CheckMissingResultReferences(tt.pipelineRunState, tt.target)
			if tt.wantErr == "" {
				if err != nil {
					t.Errorf("CheckMissingResultReferences() unexpected error: %v", err)
				}
			} else {
				if err == nil {
					t.Fatalf("CheckMissingResultReferences() expected error %q but got nil", tt.wantErr)
				}
				if err.Error() != tt.wantErr {
					t.Errorf("CheckMissingResultReferences() error = %q, want %q", err.Error(), tt.wantErr)
				}
			}
		})
	}
}

func TestValidateArrayResultsIndex(t *testing.T) {
	for _, tt := range []struct {
		name    string
		refs    ResolvedResultRefs
		wantErr string
	}{{
		name: "Empty Array",
		refs: ResolvedResultRefs{{
			Value: v1.ResultValue{
				Type:     "array",
				ArrayVal: []string{},
			},
			ResultReference: v1.ResultRef{
				PipelineTask: "aTask",
				Result:       "aResult",
				ResultsIndex: nil,
			},
			FromTaskRun: "aTaskRun",
		}},
	}, {
		name: "Reference an Empty Array",
		refs: ResolvedResultRefs{{
			Value: v1.ResultValue{
				Type:     "array",
				ArrayVal: []string{},
			},
			ResultReference: v1.ResultRef{
				PipelineTask: "aTask",
				Result:       "aResult",
				ResultsIndex: &idx1,
			},
			FromTaskRun: "aTaskRun",
		}},
		wantErr: "array Result Index 1 for Task aTask Result aResult is out of bound of size 0",
	}, {
		name: "In Bounds Array",
		refs: ResolvedResultRefs{{
			Value: v1.ResultValue{
				Type:     "array",
				ArrayVal: []string{"a", "b", "c"},
			},
			ResultReference: v1.ResultRef{
				PipelineTask: "aTask",
				Result:       "aResult",
				ResultsIndex: &idx1,
			},
			FromTaskRun: "aTaskRun",
		}},
		wantErr: "",
	}, {
		name: "Out Of Bounds Array",
		refs: ResolvedResultRefs{{
			Value: v1.ResultValue{
				Type:     "array",
				ArrayVal: []string{"a", "b"},
			},
			ResultReference: v1.ResultRef{
				PipelineTask: "aTask",
				Result:       "aResult",
				ResultsIndex: &idx2,
			},
			FromTaskRun: "aTaskRun",
		}},
		wantErr: "array Result Index 2 for Task aTask Result aResult is out of bound of size 2",
	}, {
		name: "In Bounds and Out of Bounds Array",
		refs: ResolvedResultRefs{{
			Value: v1.ResultValue{
				Type:     "array",
				ArrayVal: []string{"a", "b", "c"},
			},
			ResultReference: v1.ResultRef{
				PipelineTask: "aTask",
				Result:       "aResult",
				ResultsIndex: &idx1,
			},
			FromTaskRun: "aTaskRun",
		}, {
			Value: v1.ResultValue{
				Type:     "array",
				ArrayVal: []string{"a", "b"},
			},
			ResultReference: v1.ResultRef{
				PipelineTask: "aTask",
				Result:       "aResult",
				ResultsIndex: &idx2,
			},
			FromTaskRun: "aTaskRun",
		}},
		wantErr: "array Result Index 2 for Task aTask Result aResult is out of bound of size 2",
	}} {
		t.Run(tt.name, func(t *testing.T) {
			err := validateArrayResultsIndex(tt.refs)
			if (err != nil) && err.Error() != tt.wantErr {
				t.Errorf("validateArrayResultsIndex() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if err == nil && tt.wantErr != "" {
				t.Fatalf("Expecting error %v, but did not get an error", tt.wantErr)
			}
		})
	}
}

// childPipelineRunState contains ResolvedPipelineTasks for child Pipelines
// (Pipelines-in-Pipelines, TEP-0056) and tasks consuming their results.
var childPipelineRunState = PipelineRunState{{
	// 0: successful child Pipeline emitting string, array and object results
	ChildPipelineRunNames: []string{"aChildPipelineRun"},
	ChildPipelineRuns: []*v1.PipelineRun{{
		ObjectMeta: metav1.ObjectMeta{Name: "aChildPipelineRun"},
		Status: v1.PipelineRunStatus{
			Status: duckv1.Status{
				Conditions: duckv1.Conditions{successCondition},
			},
			PipelineRunStatusFields: v1.PipelineRunStatusFields{
				Results: []v1.PipelineRunResult{{
					Name:  "aResult",
					Value: *v1.NewStructuredValues("aChildResultValue"),
				}, {
					Name:  "arrayResult",
					Value: *v1.NewStructuredValues("arrayResultOne", "arrayResultTwo"),
				}, {
					Name:  "objectResult",
					Value: *v1.NewObject(map[string]string{"key1": "val1"}),
				}},
			},
		},
	}},
	PipelineTask: &v1.PipelineTask{
		Name:        "aChildPipelineTask",
		PipelineRef: &v1.PipelineRef{Name: "aChildPipeline"},
	},
}, {
	// 1: consumer of the child string result via params
	PipelineTask: &v1.PipelineTask{
		Name:    "bTask",
		TaskRef: &v1.TaskRef{Name: "bTask"},
		Params: []v1.Param{{
			Name:  "bParam",
			Value: *v1.NewStructuredValues("$(tasks.aChildPipelineTask.results.aResult)"),
		}},
	},
}, {
	// 2: consumer of the child array result via params - array indexing
	PipelineTask: &v1.PipelineTask{
		Name:    "cTask",
		TaskRef: &v1.TaskRef{Name: "cTask"},
		Params: []v1.Param{{
			Name:  "cParam",
			Value: *v1.NewStructuredValues("$(tasks.aChildPipelineTask.results.arrayResult[1])"),
		}},
	},
}, {
	// 3: consumer of the child object result via params
	PipelineTask: &v1.PipelineTask{
		Name:    "dTask",
		TaskRef: &v1.TaskRef{Name: "dTask"},
		Params: []v1.Param{{
			Name:  "dParam",
			Value: *v1.NewStructuredValues("$(tasks.aChildPipelineTask.results.objectResult.key1)"),
		}},
	},
}, {
	// 4: consumer of a result the child did not emit
	PipelineTask: &v1.PipelineTask{
		Name:    "eTask",
		TaskRef: &v1.TaskRef{Name: "eTask"},
		Params: []v1.Param{{
			Name:  "eParam",
			Value: *v1.NewStructuredValues("$(tasks.aChildPipelineTask.results.missingResult)"),
		}},
	},
}, {
	// 5: child Pipeline that has not finished (no succeeded condition)
	ChildPipelineRunNames: []string{"unfinishedChildPipelineRun"},
	ChildPipelineRuns: []*v1.PipelineRun{{
		ObjectMeta: metav1.ObjectMeta{Name: "unfinishedChildPipelineRun"},
	}},
	PipelineTask: &v1.PipelineTask{
		Name:        "unfinishedChildPipelineTask",
		PipelineRef: &v1.PipelineRef{Name: "unfinishedChildPipeline"},
	},
}, {
	// 6: consumer of a result from the unfinished child Pipeline
	PipelineTask: &v1.PipelineTask{
		Name:    "fTask",
		TaskRef: &v1.TaskRef{Name: "fTask"},
		Params: []v1.Param{{
			Name:  "fParam",
			Value: *v1.NewStructuredValues("$(tasks.unfinishedChildPipelineTask.results.aResult)"),
		}},
	},
}, {
	// 7: consumer of the child string result via when expressions
	PipelineTask: &v1.PipelineTask{
		Name:    "gTask",
		TaskRef: &v1.TaskRef{Name: "gTask"},
		When: []v1.WhenExpression{{
			Input:    "$(tasks.aChildPipelineTask.results.aResult)",
			Operator: selection.In,
			Values:   []string{"$(tasks.aChildPipelineTask.results.aResult)"},
		}},
	},
}, {
	// 8: failed child Pipeline that still reported a result
	ChildPipelineRunNames: []string{"failedChildPipelineRun"},
	ChildPipelineRuns: []*v1.PipelineRun{{
		ObjectMeta: metav1.ObjectMeta{Name: "failedChildPipelineRun"},
		Status: v1.PipelineRunStatus{
			Status: duckv1.Status{
				Conditions: duckv1.Conditions{failedCondition},
			},
			PipelineRunStatusFields: v1.PipelineRunStatusFields{
				Results: []v1.PipelineRunResult{{
					Name:  "hResult",
					Value: *v1.NewStructuredValues("hChildResultValue"),
				}},
			},
		},
	}},
	PipelineTask: &v1.PipelineTask{
		Name:        "failedChildPipelineTask",
		PipelineRef: &v1.PipelineRef{Name: "failedChildPipeline"},
	},
}, {
	// 9: consumer of the failed child Pipeline result
	PipelineTask: &v1.PipelineTask{
		Name:    "iTask",
		TaskRef: &v1.TaskRef{Name: "iTask"},
		Params: []v1.Param{{
			Name:  "iParam",
			Value: *v1.NewStructuredValues("$(tasks.failedChildPipelineTask.results.hResult)"),
		}},
	},
}, {
	// 10: child Pipeline with zero-length ChildPipelineRuns
	ChildPipelineRunNames: []string{"emptyChildPipelineRun"},
	ChildPipelineRuns:     []*v1.PipelineRun{},
	PipelineTask: &v1.PipelineTask{
		Name:        "emptyChildPipelineTask",
		PipelineRef: &v1.PipelineRef{Name: "emptyChildPipeline"},
	},
}, {
	// 11: consumer of a result from the child Pipeline with zero-length ChildPipelineRuns
	PipelineTask: &v1.PipelineTask{
		Name:    "jTask",
		TaskRef: &v1.TaskRef{Name: "jTask"},
		Params: []v1.Param{{
			Name:  "jParam",
			Value: *v1.NewStructuredValues("$(tasks.emptyChildPipelineTask.results.aResult)"),
		}},
	},
}, {
	// 12: consumer of the child array result as a whole array
	PipelineTask: &v1.PipelineTask{
		Name:    "kTask",
		TaskRef: &v1.TaskRef{Name: "kTask"},
		Params: []v1.Param{{
			Name:  "kParam",
			Value: *v1.NewStructuredValues("$(tasks.aChildPipelineTask.results.arrayResult[*])"),
		}},
	},
}, {
	// 13: single consumer of two different results from the same child Pipeline
	PipelineTask: &v1.PipelineTask{
		Name:    "lTask",
		TaskRef: &v1.TaskRef{Name: "lTask"},
		Params: []v1.Param{{
			Name:  "lParamOne",
			Value: *v1.NewStructuredValues("$(tasks.aChildPipelineTask.results.aResult)"),
		}, {
			Name:  "lParamTwo",
			Value: *v1.NewStructuredValues("$(tasks.aChildPipelineTask.results.objectResult.key1)"),
		}},
	},
}}

func TestResolveResultRefs_ChildPipeline(t *testing.T) {
	for _, tt := range []struct {
		name             string
		pipelineRunState PipelineRunState
		targets          PipelineRunState
		want             ResolvedResultRefs
		wantErr          bool
		wantErrSubstr    string
		wantPt           string
	}{{
		name:             "Test successful child pipeline result references resolution - string result - params",
		pipelineRunState: childPipelineRunState,
		targets: PipelineRunState{
			childPipelineRunState[1],
		},
		want: ResolvedResultRefs{{
			Value: *v1.NewStructuredValues("aChildResultValue"),
			ResultReference: v1.ResultRef{
				PipelineTask: "aChildPipelineTask",
				Result:       "aResult",
			},
			FromPipelineRun: "aChildPipelineRun",
		}},
		wantErr: false,
	}, {
		name:             "Test successful child pipeline result references resolution - array result - array indexing",
		pipelineRunState: childPipelineRunState,
		targets: PipelineRunState{
			childPipelineRunState[2],
		},
		want: ResolvedResultRefs{{
			Value: *v1.NewStructuredValues("arrayResultOne", "arrayResultTwo"),
			ResultReference: v1.ResultRef{
				PipelineTask: "aChildPipelineTask",
				Result:       "arrayResult",
				ResultsIndex: &idx1,
			},
			FromPipelineRun: "aChildPipelineRun",
		}},
		wantErr: false,
	}, {
		name:             "Test successful child pipeline result references resolution - object result",
		pipelineRunState: childPipelineRunState,
		targets: PipelineRunState{
			childPipelineRunState[3],
		},
		want: ResolvedResultRefs{{
			Value: *v1.NewObject(map[string]string{"key1": "val1"}),
			ResultReference: v1.ResultRef{
				PipelineTask: "aChildPipelineTask",
				Result:       "objectResult",
				Property:     "key1",
			},
			FromPipelineRun: "aChildPipelineRun",
		}},
		wantErr: false,
	}, {
		name:             "Test unsuccessful child pipeline result references resolution - missing result",
		pipelineRunState: childPipelineRunState,
		targets: PipelineRunState{
			childPipelineRunState[4],
		},
		want:          nil,
		wantErr:       true,
		wantErrSubstr: "Could not find result with name",
		wantPt:        "aChildPipelineTask",
	}, {
		name:             "Test unsuccessful child pipeline result references resolution - child pipeline not finished",
		pipelineRunState: childPipelineRunState,
		targets: PipelineRunState{
			childPipelineRunState[6],
		},
		want:          nil,
		wantErr:       true,
		wantErrSubstr: "was not finished",
		wantPt:        "unfinishedChildPipelineTask",
	}, {
		name:             "Test successful child pipeline result references resolution - when expressions",
		pipelineRunState: childPipelineRunState,
		targets: PipelineRunState{
			childPipelineRunState[7],
		},
		want: ResolvedResultRefs{{
			Value: *v1.NewStructuredValues("aChildResultValue"),
			ResultReference: v1.ResultRef{
				PipelineTask: "aChildPipelineTask",
				Result:       "aResult",
			},
			FromPipelineRun: "aChildPipelineRun",
		}},
		wantErr: false,
	}, {
		name:             "Test successful child pipeline result references resolution - failed child pipelinerun",
		pipelineRunState: childPipelineRunState,
		targets: PipelineRunState{
			childPipelineRunState[9],
		},
		want: ResolvedResultRefs{{
			Value: *v1.NewStructuredValues("hChildResultValue"),
			ResultReference: v1.ResultRef{
				PipelineTask: "failedChildPipelineTask",
				Result:       "hResult",
			},
			FromPipelineRun: "failedChildPipelineRun",
		}},
		wantErr: false,
	}, {
		name:             "Test successful child pipeline result references resolution - whole array result",
		pipelineRunState: childPipelineRunState,
		targets: PipelineRunState{
			childPipelineRunState[12],
		},
		want: ResolvedResultRefs{{
			Value: *v1.NewStructuredValues("arrayResultOne", "arrayResultTwo"),
			ResultReference: v1.ResultRef{
				PipelineTask: "aChildPipelineTask",
				Result:       "arrayResult",
			},
			FromPipelineRun: "aChildPipelineRun",
		}},
		wantErr: false,
	}, {
		// Guards the sort helper: two refs resolved from the same child PipelineRun tie on
		// the run name, so lessResolvedResultRefs must break the tie on the result name.
		// Without that, cmpopts.SortSlices panics instead of reporting a diff.
		name:             "Test successful child pipeline result references resolution - two results, one consumer",
		pipelineRunState: childPipelineRunState,
		targets: PipelineRunState{
			childPipelineRunState[13],
		},
		want: ResolvedResultRefs{{
			Value: *v1.NewStructuredValues("aChildResultValue"),
			ResultReference: v1.ResultRef{
				PipelineTask: "aChildPipelineTask",
				Result:       "aResult",
			},
			FromPipelineRun: "aChildPipelineRun",
		}, {
			Value: *v1.NewObject(map[string]string{"key1": "val1"}),
			ResultReference: v1.ResultRef{
				PipelineTask: "aChildPipelineTask",
				Result:       "objectResult",
				Property:     "key1",
			},
			FromPipelineRun: "aChildPipelineRun",
		}},
		wantErr: false,
	}} {
		t.Run(tt.name, func(t *testing.T) {
			got, pt, err := ResolveResultRefs(tt.pipelineRunState, tt.targets)
			if (err != nil) != tt.wantErr {
				t.Errorf("ResolveResultRefs() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if err != nil && tt.wantErrSubstr != "" && !strings.Contains(err.Error(), tt.wantErrSubstr) {
				t.Errorf("ResolveResultRefs() error = %v, want error containing %q", err, tt.wantErrSubstr)
			}
			if d := cmp.Diff(tt.want, got, cmpopts.SortSlices(lessResolvedResultRefs)); d != "" {
				t.Fatalf("ResolveResultRef %s", diff.PrintWantGot(d))
			}
			if d := cmp.Diff(tt.wantPt, pt); d != "" {
				t.Fatalf("ResolvedPipelineTask %s", diff.PrintWantGot(d))
			}
		})
	}
}

func TestCheckMissingResultReferences_ChildPipeline(t *testing.T) {
	for _, tt := range []struct {
		name             string
		pipelineRunState PipelineRunState
		target           *ResolvedPipelineTask
		wantErr          string
	}{{
		name:             "Valid: result present in child pipelinerun status results",
		pipelineRunState: childPipelineRunState,
		target:           childPipelineRunState[1],
	}, {
		name:             "Invalid: child pipeline task with zero-length ChildPipelineRuns",
		pipelineRunState: childPipelineRunState,
		target:           childPipelineRunState[11],
		wantErr:          `Result reference error: Internal result ref "emptyChildPipelineTask" has zero-length ChildPipelineRuns`,
	}, {
		name:             "Invalid: successful child pipeline missing the referenced result",
		pipelineRunState: childPipelineRunState,
		target:           childPipelineRunState[4],
		wantErr:          `task "aChildPipelineTask" completed successfully but did not emit the result "missingResult", which is referenced by task "eTask"`,
	}, {
		name:             "Invalid: failed child pipeline missing the referenced result uses original error",
		pipelineRunState: childPipelineRunState,
		target: &ResolvedPipelineTask{
			PipelineTask: &v1.PipelineTask{
				Name:    "consumer",
				TaskRef: &v1.TaskRef{Name: "consumer-task"},
				Params: []v1.Param{{
					Name:  "input",
					Value: *v1.NewStructuredValues("$(tasks.failedChildPipelineTask.results.missingResult)"),
				}},
			},
		},
		wantErr: "Invalid task result reference: Could not find result with name missingResult for pipeline task failedChildPipelineTask",
	}} {
		t.Run(tt.name, func(t *testing.T) {
			err := CheckMissingResultReferences(tt.pipelineRunState, tt.target)
			if tt.wantErr == "" {
				if err != nil {
					t.Errorf("CheckMissingResultReferences() unexpected error: %v", err)
				}
			} else {
				if err == nil {
					t.Fatalf("CheckMissingResultReferences() expected error %q but got nil", tt.wantErr)
				}
				if err.Error() != tt.wantErr {
					t.Errorf("CheckMissingResultReferences() error = %q, want %q", err.Error(), tt.wantErr)
				}
			}
		})
	}
}

func TestParamValueFromCustomRunResult(t *testing.T) {
	type args struct {
		result string
	}
	tests := []struct {
		name string
		args args
		want *v1.ParamValue
	}{
		{
			name: "multiple array elements result",
			args: args{
				result: `["amd64", "arm64"]`,
			},
			want: &v1.ParamValue{
				Type:     "array",
				ArrayVal: []string{"amd64", "arm64"},
			},
		},
		{
			name: "single array elements result",
			args: args{
				result: `[ "amd64" ]`,
			},
			want: &v1.ParamValue{
				Type:     "array",
				ArrayVal: []string{"amd64"},
			},
		},
		{
			name: "simple string result",
			args: args{
				result: "amd64",
			},
			want: &v1.ParamValue{
				Type:      "string",
				StringVal: "amd64",
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := paramValueFromCustomRunResult(tt.args.result)
			if d := cmp.Diff(tt.want, got); d != "" {
				t.Fatalf("paramValueFromCustomRunResult %s", diff.PrintWantGot(d))
			}
		})
	}
}
