package activity_changed

import (
	"adventuria/internal/adventuria/model"
	"context"
	"errors"
)

type activitiesService interface {
	GetByIDs(ctx context.Context, ids []string) ([]*model.Activity, error)
}

type playerEventsService interface {
	Save(ctx context.Context, playerEvent *model.PlayerEventInfo) (*model.PlayerEventInfo, error)
}

func GetActivities(
	ctx context.Context,
	activitiesService activitiesService,
	previousActivityId, newActivityId string,
) (previousActivity, newActivity *model.Activity, err error) {
	activities, err := activitiesService.GetByIDs(ctx, []string{
		previousActivityId,
		newActivityId,
	})
	if err != nil {
		return nil, nil, err
	}

	if len(activities) != 2 {
		return nil, nil, errors.New("activity_changed: some activities not found")
	}

	for _, activity := range activities {
		switch activity.ID() {
		case previousActivityId:
			previousActivity = activity
		case newActivityId:
			newActivity = activity
		}
	}

	return previousActivity, newActivity, nil
}

func RecordActivityChange(
	ctx context.Context,
	playerEventsService playerEventsService,
	player *model.Player,
	previousActivity, newActivity *model.Activity,
) (*model.PlayerEventInfo, error) {
	activityChangedEvent, err := NewPlayerEvent(
		model.PlayerEventCreate{
			Player: player.ID(),
			Season: player.Progress().Season(),
			Action: player.Progress().LastAction(),
		},
		Payload{
			NameFrom: previousActivity.Name(),
			NameTo:   newActivity.Name(),
		},
	)
	if err != nil {
		return nil, err
	}

	return playerEventsService.Save(ctx, activityChangedEvent)
}
