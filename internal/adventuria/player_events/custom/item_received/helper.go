package item_received

import (
	"adventuria/internal/adventuria/model"
	"context"
)

type playerEventsService interface {
	Save(ctx context.Context, playerEvent *model.PlayerEventInfo) (*model.PlayerEventInfo, error)
}

func RecordItemReceived(
	ctx context.Context,
	playerEventsService playerEventsService,
	player *model.Player,
	item *model.Item,
	source Source,
) (*model.PlayerEventInfo, error) {
	itemReceivedEvent, err := NewPlayerEvent(
		model.PlayerEventCreate{
			Player: player.ID(),
			Season: player.Progress().Season(),
			Action: player.LastAction().ID(),
		},
		Payload{
			ItemId:   item.ID(),
			ItemName: item.Name(),
			ItemType: item.Type(),
			Source:   source,
		},
	)
	if err != nil {
		return nil, err
	}

	return playerEventsService.Save(ctx, itemReceivedEvent)
}
