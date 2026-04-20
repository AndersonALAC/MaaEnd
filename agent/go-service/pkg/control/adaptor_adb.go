// Copyright (c) 2026 Harry Huang
package control

import (
	"time"

	maa "github.com/MaaXYZ/maa-framework-go/v4"
	"github.com/rs/zerolog"
	"github.com/rs/zerolog/log"
)

type ADBControlAdaptor struct {
	ctx  *maa.Context
	ctrl *maa.Controller
	w    int
	h    int

	pm               PlayerMovement
	lastMotionIsWalk bool
}

func newADBControlAdaptor(ctx *maa.Context, ctrl *maa.Controller, w, h int) *ADBControlAdaptor {
	return &ADBControlAdaptor{ctx, ctrl, w, h, MovementStop, false}
}

func (aca *ADBControlAdaptor) Ctx() *maa.Context {
	return aca.ctx
}

func (aca *ADBControlAdaptor) TouchDown(contact, x, y int, delayMillis int) {
	aca.executeControlJob(
		"touch_move",
		controlActionLogFields{Contact: &contact, X: &x, Y: &y, DelayMillis: &delayMillis},
		func() *maa.Job { return aca.ctrl.PostTouchMove(int32(contact), int32(x), int32(y), 1) },
	)
	aca.executeControlJob(
		"touch_down",
		controlActionLogFields{Contact: &contact, X: &x, Y: &y, DelayMillis: &delayMillis},
		func() *maa.Job { return aca.ctrl.PostTouchDown(int32(contact), int32(x), int32(y), 1) },
	)
	time.Sleep(time.Duration(delayMillis) * time.Millisecond)
}

func (aca *ADBControlAdaptor) TouchUp(contact int, delayMillis int) {
	aca.executeControlJob(
		"touch_up",
		controlActionLogFields{Contact: &contact, DelayMillis: &delayMillis},
		func() *maa.Job { return aca.ctrl.PostTouchUp(int32(contact)) },
	)
	time.Sleep(time.Duration(delayMillis) * time.Millisecond)
}

func (aca *ADBControlAdaptor) TouchClick(contact, x, y int, durationMillis, delayMillis int) {
	aca.executeControlJob(
		"touch_move",
		controlActionLogFields{Contact: &contact, X: &x, Y: &y, DurationMillis: &durationMillis, DelayMillis: &delayMillis},
		func() *maa.Job { return aca.ctrl.PostTouchMove(int32(contact), int32(x), int32(y), 1) },
	)
	aca.executeControlJob(
		"touch_down",
		controlActionLogFields{Contact: &contact, X: &x, Y: &y, DurationMillis: &durationMillis, DelayMillis: &delayMillis},
		func() *maa.Job { return aca.ctrl.PostTouchDown(int32(contact), int32(x), int32(y), 1) },
	)
	time.Sleep(time.Duration(durationMillis) * time.Millisecond)
	aca.executeControlJob(
		"touch_up",
		controlActionLogFields{Contact: &contact, X: &x, Y: &y, DurationMillis: &durationMillis, DelayMillis: &delayMillis},
		func() *maa.Job { return aca.ctrl.PostTouchUp(int32(contact)) },
	)
	time.Sleep(time.Duration(delayMillis) * time.Millisecond)
}

func (aca *ADBControlAdaptor) Swipe(contact, x, y, dx, dy int, durationMillis, delayMillis int) {
	aca.executeControlJob(
		"swipe",
		controlActionLogFields{
			Contact:        &contact,
			X:              &x,
			Y:              &y,
			DX:             &dx,
			DY:             &dy,
			DurationMillis: &durationMillis,
			DelayMillis:    &delayMillis,
		},
		func() *maa.Job {
			return aca.ctrl.PostSwipeV2(int32(x), int32(y), int32(x+dx), int32(y+dy), time.Duration(durationMillis)*time.Millisecond, int32(contact), 1)
		},
	)
	time.Sleep(time.Duration(delayMillis) * time.Millisecond)
}

func (aca *ADBControlAdaptor) SwipeHover(contact, x, y, dx, dy int, durationMillis, delayMillis int) {
	aca.executeControlJob(
		"swipe_hover",
		controlActionLogFields{
			Contact:        &contact,
			X:              &x,
			Y:              &y,
			DX:             &dx,
			DY:             &dy,
			DurationMillis: &durationMillis,
			DelayMillis:    &delayMillis,
		},
		func() *maa.Job {
			return aca.ctrl.PostSwipeV2(int32(x), int32(y), int32(x+dx), int32(y+dy), time.Duration(durationMillis)*time.Millisecond, int32(contact), 0)
		},
	)
	time.Sleep(time.Duration(delayMillis) * time.Millisecond)
}

func (aca *ADBControlAdaptor) KeyDown(keyCode int, delayMillis int) {
	aca.executeControlJob(
		"key_down",
		controlActionLogFields{KeyCode: &keyCode, DelayMillis: &delayMillis},
		func() *maa.Job { return aca.ctrl.PostKeyDown(int32(keyCode)) },
	)
	time.Sleep(time.Duration(delayMillis) * time.Millisecond)
}

func (aca *ADBControlAdaptor) KeyUp(keyCode int, delayMillis int) {
	aca.executeControlJob(
		"key_up",
		controlActionLogFields{KeyCode: &keyCode, DelayMillis: &delayMillis},
		func() *maa.Job { return aca.ctrl.PostKeyUp(int32(keyCode)) },
	)
	time.Sleep(time.Duration(delayMillis) * time.Millisecond)
}

func (aca *ADBControlAdaptor) KeyType(keyCode int, delayMillis int) {
	aca.executeControlJob(
		"key_type",
		controlActionLogFields{KeyCode: &keyCode, DelayMillis: &delayMillis},
		func() *maa.Job { return aca.ctrl.PostClickKey(int32(keyCode)) },
	)
	time.Sleep(time.Duration(delayMillis) * time.Millisecond)
}

func (aca *ADBControlAdaptor) RotateCamera(dx, dy int) {
	cx, cy := aca.w/4*3, aca.h/2
	aca.Swipe(cameraContact, cx, cy, dx, dy, defaultTouchActionDelayMillis*5/2, 0)
}

func (aca *ADBControlAdaptor) GetPlayerMovement() PlayerMovement {
	return aca.pm
}

func (aca *ADBControlAdaptor) SetPlayerMovement(movement PlayerMovement, policy PlayerMovementPolicy) {
	joystickRunForward := func() {
		aca.TouchDown(joystickContact, JOYSTICK_CENTER_X, JOYSTICK_CENTER_Y+JOYSTICK_RUN_DY, 0)
	}
	joystickWalkForward := func() {
		aca.TouchDown(joystickContact, JOYSTICK_CENTER_X, JOYSTICK_CENTER_Y+JOYSTICK_WALK_DY, 0)
	}
	joystickStopForward := func() {
		aca.TouchUp(joystickContact, defaultTouchActionDelayMillis)
	}

	if movement.Equals(aca.pm) {
		if policy >= PolicyActive {
			// Actively ensure moving state
			if movement.speed >= MovementRun.speed {
				joystickRunForward()
			} else if movement.speed > MovementStop.speed {
				joystickWalkForward()
			} else {
				joystickStopForward()
			}
		}
		return
	}

	// Note: Currently "sprint" is temporarily disabled in ADB
	if movement.speed >= MovementSprint.speed {
		movement = MovementRun
	}

	if movement.speed <= MovementStop.speed {
		// Stop moving forward
		joystickStopForward()
	} else {
		if aca.lastMotionIsWalk {
			if movement.speed >= MovementSprint.speed {
				// Set to "sprint"
				aca.TouchClick(sprintButtonContact, SPRINT_BUTTON_X, SPRINT_BUTTON_Y, defaultTouchActionDelayMillis, 0)
				aca.lastMotionIsWalk = false
			} else if movement.speed >= MovementRun.speed {
				// Set to "run"
				if policy >= PolicyDefault {
					joystickRunForward()
				}
				aca.lastMotionIsWalk = false
			} else {
				// Already in "walk", do nothing
			}
		} else {
			if movement.speed < MovementRun.speed {
				// Set to "walk"
				joystickWalkForward()
				aca.lastMotionIsWalk = true
			} else if movement.speed < MovementSprint.speed {
				if policy >= PolicyDefault {
					if aca.pm.speed >= MovementSprint.speed {
						// Set to "stop" temporarily to terminate the "sprint" state, then set to "run"
						aca.TouchUp(joystickContact, defaultTouchActionDelayMillis)
					} else {
						// Already in "run", do nothing else
					}
					joystickRunForward()
				}
			} else {
				// Set to "sprint"
				aca.TouchClick(sprintButtonContact, SPRINT_BUTTON_X, SPRINT_BUTTON_Y, defaultTouchActionDelayMillis, 0)
				if policy >= PolicyDefault {
					joystickRunForward()
				}
			}
		}
	}
	aca.pm = movement
}

func (aca *ADBControlAdaptor) PlayerJump() {
	aca.TouchClick(jumpButtonContact, JUMP_BUTTON_X, JUMP_BUTTON_Y, defaultTouchActionDelayMillis*4, 0)
}

func (aca *ADBControlAdaptor) AggressivelyResetCamera() {
	// ADB has no need to reset camera aggressively
}

func (aca *ADBControlAdaptor) AggressivelyResetPlayerMovement() {
	// ADB has no need to reset player movement aggressively
}

const (
	JOYSTICK_CENTER_X = 195
	JOYSTICK_CENTER_Y = 551
	JOYSTICK_WALK_DY  = -15
	JOYSTICK_RUN_DY   = -90

	JUMP_BUTTON_X = 1166
	JUMP_BUTTON_Y = 475

	SPRINT_BUTTON_X = 1166
	SPRINT_BUTTON_Y = 620
)

const (
	joystickContact               = 0
	cameraContact                 = 1
	sprintButtonContact           = 2
	jumpButtonContact             = 3
	defaultTouchActionDelayMillis = 50
)

type controlActionLogFields struct {
	Contact        *int
	X              *int
	Y              *int
	DX             *int
	DY             *int
	DurationMillis *int
	DelayMillis    *int
	KeyCode        *int
}

type controlJob interface {
	Status() maa.Status
	Wait()
}

type maaControlJob struct {
	job *maa.Job
}

func (j maaControlJob) Status() maa.Status {
	return j.job.Status()
}

func (j maaControlJob) Wait() {
	j.job.Wait()
}

type controlJobResult struct {
	OK              bool
	Stage           string
	SubmittedStatus maa.Status
	FinalStatus     maa.Status
}

const (
	controlJobStagePost = "post"
	controlJobStageWait = "wait"
)

func evaluateControlJob(job controlJob) controlJobResult {
	result := controlJobResult{
		SubmittedStatus: job.Status(),
	}
	if result.SubmittedStatus.Invalid() || result.SubmittedStatus.Failure() {
		result.Stage = controlJobStagePost
		result.FinalStatus = result.SubmittedStatus
		return result
	}

	job.Wait()
	result.FinalStatus = job.Status()
	if result.FinalStatus.Invalid() || result.FinalStatus.Failure() {
		result.Stage = controlJobStageWait
		return result
	}

	result.OK = true
	return result
}

func (aca *ADBControlAdaptor) executeControlJob(operation string, fields controlActionLogFields, submit func() *maa.Job) {
	result := evaluateControlJob(maaControlJob{job: submit()})

	event := log.Debug().
		Str("component", "ADBControlAdaptor").
		Str("operation", operation).
		Str("controller_type", aca.currentControlType()).
		Str("task", aca.currentTaskName()).
		Str("submitted_status", result.SubmittedStatus.String()).
		Str("final_status", result.FinalStatus.String())
	event = appendControlActionFields(event, fields)

	if !result.OK {
		errorEvent := log.Error().
			Str("component", "ADBControlAdaptor").
			Str("operation", operation).
			Str("controller_type", aca.currentControlType()).
			Str("task", aca.currentTaskName()).
			Str("failure_stage", result.Stage).
			Str("submitted_status", result.SubmittedStatus.String()).
			Str("final_status", result.FinalStatus.String())
		appendControlActionFields(errorEvent, fields).Msg("control action failed")
		return
	}

	event.Msg("control action completed")
}

func appendControlActionFields(event *zerolog.Event, fields controlActionLogFields) *zerolog.Event {
	if fields.Contact != nil {
		event = event.Int("contact", *fields.Contact)
	}
	if fields.X != nil {
		event = event.Int("x", *fields.X)
	}
	if fields.Y != nil {
		event = event.Int("y", *fields.Y)
	}
	if fields.DX != nil {
		event = event.Int("dx", *fields.DX)
	}
	if fields.DY != nil {
		event = event.Int("dy", *fields.DY)
	}
	if fields.DurationMillis != nil {
		event = event.Int("duration_ms", *fields.DurationMillis)
	}
	if fields.DelayMillis != nil {
		event = event.Int("delay_ms", *fields.DelayMillis)
	}
	if fields.KeyCode != nil {
		event = event.Int("key_code", *fields.KeyCode)
	}
	return event
}

func (aca *ADBControlAdaptor) currentControlType() string {
	if normalized := NormalizeControlType(CachedControlType); normalized != "" {
		return normalized
	}
	if aca.ctrl == nil {
		return ""
	}
	controlType, err := GetControlType(aca.ctrl)
	if err != nil {
		return ""
	}
	return controlType
}

func (aca *ADBControlAdaptor) currentTaskName() string {
	if aca.ctx == nil || aca.ctx.GetTaskJob() == nil {
		return ""
	}
	detail, err := aca.ctx.GetTaskJob().GetDetail()
	if err != nil || detail == nil {
		return ""
	}
	return detail.Entry
}
