package change_activity_by_id

import (
	"adventuria/internal/adventuria/model"
	"context"
)

var _ model.Verifiable = (*ChangeActivityById)(nil)

func (c *ChangeActivityById) Verify(ctx context.Context, value string) error {
	payload, err := NewPayloadFromJSON([]byte(value))
	if err != nil {
		return err
	}

	_, err = c.activities.GetByID(ctx, payload.ActivityId)
	if err != nil {
		return err
	}

	return nil
}
