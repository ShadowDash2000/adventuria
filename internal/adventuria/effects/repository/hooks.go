package repository

import (
	"adventuria/internal/adventuria/effects"
	"adventuria/internal/adventuria/errs"
	"adventuria/internal/adventuria/model"
	"adventuria/internal/adventuria/schema"
	"context"
	"fmt"

	"ganigeorgiev.com/pocketbase/pocketbase/core"
)

func BindHooks(pb core.App) {
	pb.OnRecordValidate(schema.CollectionEffects).BindFunc(func(e *core.RecordEvent) error {
		err := verify(e.App.Context(), RecordToEffect(e.Record))
		if err != nil {
			return err
		}
		return e.Next()
	})
}

func verify(ctx context.Context, effectInfo *model.EffectInfo) error {
	effectDef, ok := effects.Get(effectInfo.Type())
	if !ok {
		return fmt.Errorf("%w: %s", errs.ErrUnknownEffectType, effectInfo.Type())
	}

	effect, err := effectDef.New(effectInfo)
	if err != nil {
		return err
	}

	effectVerifiable, ok := effect.(model.Verifiable)
	if ok {
		return effectVerifiable.Verify(ctx, string(effectInfo.Payload()))
	}

	return nil
}
