package session

import (
	"airlink/internal/cast"
	"airlink/internal/diagnostic"
	"context"
	"math/bits"
	"time"
)

type destination struct {
	fields cast.Fields
	apply  cast.Apply
	ctx    context.Context
}

// 手机音量键改变的是当前会话，不把这次手动恢复外放变成以后的偏好。
func (v View) ForNextCast(p cast.Profile) cast.Profile {
	if v.ManualAudio && p.Output(false) == cast.Both {
		p.SetOutput(cast.Computer)
	}
	return p
}

func (v *View) phoneVolumeChanged() {
	if v.Mode != Direct || v.Applying.Has(cast.Sound) || v.Profile.Output(false) != cast.Computer {
		return
	}
	v.ManualAudio = v.Preferred().Output(false) == cast.Computer
	v.Profile.SetOutput(cast.Both)
	if v.ManualAudio && v.Pending.Valid() {
		v.Pending.SetOutput(cast.Both)
	}
	v.LastApplied &^= cast.Sound
}

func (v View) Deferred() cast.Fields {
	if !v.Pending.Valid() {
		return 0
	}
	return v.Profile.Diff(v.Pending, v.Mode == Fast) &^ v.Applying
}

// 绑定仅对当前会话有效。旧窗口的更新即便迟到也无法覆盖新会话。
func (h *Hub) binder(ctx context.Context, generation uint64) cast.Bind {
	return func(fields cast.Fields, apply cast.Apply) {
		h.mu.Lock()
		defer h.mu.Unlock()
		if h.closed || generation != h.generation || ctx.Err() != nil || apply == nil {
			return
		}
		fields &= (cast.WindowFields | cast.MobileFields) &^ h.view.Available
		if fields == 0 {
			return
		}
		h.destinations = append(h.destinations, destination{fields, apply, ctx})
		h.view.Available |= fields
		if fields.Has(cast.MobileFields) {
			diagnostic.Event("LIVE-READY", bits.OnesCount16(uint16(fields&cast.MobileFields)))
		}
		h.applyLocked()
	}
}

func (h *Hub) applyLocked() {
	v := &h.view
	if !v.Pending.Valid() || !v.Busy() {
		return
	}
	changed := v.Profile.Diff(v.Pending, v.Mode == Fast)
	v.FailedFields &= changed
	if changed == 0 && v.Applying == 0 {
		v.Profile = v.Pending
		v.Pending = cast.Profile{}
		return
	}
	if v.Phase != Playing {
		return
	}
	for _, dst := range h.destinations {
		if v.Applying.Has(dst.fields) || dst.ctx.Err() != nil {
			continue
		}
		m := changed & dst.fields &^ v.FailedFields
		if m == 0 {
			continue
		}
		h.sequence++
		task := cast.Update{ID: h.sequence, Fields: m, Profile: v.Pending}
		v.Applying |= m
		generation := h.generation
		h.workers.Add(1)
		go func() {
			defer h.workers.Done()
			ctx, cancel := context.WithTimeout(dst.ctx, 7*time.Second)
			defer cancel()
			applied := dst.apply(ctx, task) & task.Fields
			h.mu.Lock()
			defer h.mu.Unlock()
			if h.closed || h.generation != generation || dst.ctx.Err() != nil || !v.Busy() {
				return
			}
			v.Applying &^= m
			diagnostic.Event("LIVE-APPLY", bits.OnesCount16(uint16(applied)), bits.OnesCount16(uint16(m&^applied)))
			v.Profile = v.Profile.Merge(task.Profile, applied)
			if applied.Has(cast.Sound) {
				v.Meter.Sound = task.Profile.Output(v.Mode == Fast)
				v.Meter.PhoneAdjusted = false
			}
			superseded := task.Profile.Diff(v.Preferred(), v.Mode == Fast)
			v.FailedFields |= m &^ (applied | superseded)
			if applied != 0 {
				v.LastApplied |= applied
				v.AppliedAt = time.Now()
			}
			h.applyLocked()
		}()
	}
}
