package repository

import (
	"adventuria/internal/adventuria/errs"
	"adventuria/internal/adventuria/model"
	"adventuria/internal/adventuria/schema"
	"adventuria/pkg/pbtransaction"
	"context"
	"database/sql"
	"errors"

	"ganigeorgiev.com/pocketbase/dbx"
	"ganigeorgiev.com/pocketbase/pocketbase/core"
)

type Repository struct {
	pb core.App
}

func NewRepository(pb core.App) *Repository {
	return &Repository{pb: pb}
}

func (r *Repository) GetByIdDb(ctx context.Context, idDb string) (*model.Company, error) {
	pb := pbtransaction.GetCtxTransactionOrApp(ctx, r.pb).WithContext(ctx)

	var record core.Record
	err := pb.RecordQuery(schema.CollectionCompanies).
		Where(dbx.HashExp{
			schema.CompanySchema.IdDb: idDb,
		}).
		Limit(1).
		One(&record)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, errs.ErrCompanyNotFound
		}

		return nil, err
	}

	return RecordToCompany(&record), nil
}

func (r *Repository) Create(ctx context.Context, company *model.Company) (*model.Company, error) {
	pb := pbtransaction.GetCtxTransactionOrApp(ctx, r.pb).WithContext(ctx)

	collection, err := pb.FindCollectionByNameOrId(schema.CollectionCompanies)
	if err != nil {
		return nil, err
	}

	record := core.NewRecord(collection)
	CompanyToRecord(company, record)

	err = pb.Save(record)
	if err != nil {
		return nil, err
	}

	return RecordToCompany(record), nil
}

func (r *Repository) Update(ctx context.Context, company *model.Company) (*model.Company, error) {
	pb := pbtransaction.GetCtxTransactionOrApp(ctx, r.pb).WithContext(ctx)

	record, err := pb.FindRecordById(schema.CollectionCompanies, company.ID())
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, errs.ErrCompanyNotFound
		}
		return nil, err
	}

	CompanyToRecord(company, record)
	err = pb.Save(record)
	if err != nil {
		return nil, err
	}

	return RecordToCompany(record), nil
}
