package setu

import (
	"context"
	"errors"
	"fmt"
	"math"
	"time"

	"github.com/AlonaBot/AlonaBot/sdk"
	"github.com/AlonaBot/AlonaBot/sdk/config"
	"github.com/AlonaBot/AlonaBot/sdk/message"
	"github.com/AlonaBot/AlonaBot/sdk/task"
)

var revokePictures = task.Define[pictureRevocation]("revoke_pictures")

type pictureRevocation struct {
	Refs []string `json:"refs"`
}

func revokeDelay(values config.Values, adult bool) (time.Duration, error) {
	scope := values.String("auto_revoke_scope")
	if scope != "all" && !(scope == safeMode && !adult || scope == adultMode && adult) {
		return 0, nil
	}
	seconds := values.Int("auto_revoke_delay")
	if seconds < 0 || seconds > math.MaxInt64/int64(time.Second) {
		return 0, fmt.Errorf("auto_revoke_delay is out of range: %d", seconds)
	}
	return time.Duration(seconds) * time.Second, nil
}

func scheduleRevoke(ctx context.Context, sent *message.SendResult, delay time.Duration) error {
	if delay == 0 || sent == nil {
		return nil
	}
	refs := sent.Refs()
	if len(refs) == 0 {
		if sent.Status == message.SendAccepted || sent.Status == message.SendPartial {
			return errors.New("cannot schedule picture revocation: the adapter returned no confirmed message IDs")
		}
		return nil
	}
	if _, err := revokePictures.At(ctx, time.Now().Add(delay), pictureRevocation{Refs: refs}); err != nil {
		return fmt.Errorf("schedule picture revocation: %w", err)
	}
	return nil
}

func revokeSentPictures(ctx *sdk.TaskContext, revocation pictureRevocation) error {
	result, err := ctx.Delete(revocation.Refs...)
	if result == nil {
		return fmt.Errorf("revoke pictures: %w", err)
	}
	failures := []error{err}
	for _, reply := range result.Items {
		if reply.Status == message.PartAccepted {
			continue
		}
		if reply.Error != nil {
			failures = append(failures, fmt.Errorf("revoke message %s: %w", reply.PlatformMessageID, reply.Error))
		} else {
			failures = append(failures, fmt.Errorf("revoke message %s: status %d", reply.PlatformMessageID, reply.Status))
		}
	}
	return errors.Join(failures...)
}
