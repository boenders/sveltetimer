package workitemsapi

import (
	"context"

	"github.com/boeders/svelte-timer-backend/ent"
	"github.com/boeders/svelte-timer-backend/ent/project"
	"github.com/boeders/svelte-timer-backend/ent/user"
	"github.com/boeders/svelte-timer-backend/ent/workitem"
	"github.com/google/uuid"
)

func NewRepository(client *ent.Client) workitemRepository {
	return workitemRepositoryImpl{client}
}

type workitemRepositoryImpl struct {
	entClient *ent.Client
}

func (r workitemRepositoryImpl) createWorkItem(ctx context.Context, workitem workItemModel) (*ent.Workitem, error) {
	creationBuilder := r.entClient.Workitem.
		Create().
		SetDay(workitem.Day).
		SetStartTime(workitem.StartTime).
		SetItemtype(workitem.ItemType).
		SetLocationID(workitem.Location).
		SetProjectID(workitem.Project)
	if workitem.EndTime != 0 {
		creationBuilder.SetEndTime(workitem.EndTime)
	}
	return creationBuilder.
		Save(ctx)
}

func (r workitemRepositoryImpl) getWorkItems(ctx context.Context, userid string, start int, count int) ([]*ent.Workitem, error) {
	return r.entClient.Workitem.Query().
		Where(workitem.HasProjectWith(project.HasOwnerWith(user.ID(userid)))).
		Offset(start).
		Limit(count).
		All(ctx)
}

func (r workitemRepositoryImpl) getWorkItemsOn(ctx context.Context, userid string, day string) ([]*ent.Workitem, error) {
	return r.entClient.Workitem.Query().
		Where(workitem.HasProjectWith(project.HasOwnerWith(user.ID(userid)))).
		Where(workitem.Day(day)).
		All(ctx)
}

func (r workitemRepositoryImpl) getWorkItemsBetween(ctx context.Context, userid string, start int, end int) ([]*ent.Workitem, error) {
	return r.entClient.Workitem.Query().
		Where(workitem.HasProjectWith(project.HasOwnerWith(user.ID(userid)))).
		Where(workitem.StartTimeGTE(start)).
		Where(workitem.StartTimeLTE(end)).
		All(ctx)
}

func (r workitemRepositoryImpl) getWorkItem(ctx context.Context, workitemid uuid.UUID) (*ent.Workitem, error) {
	return r.entClient.Workitem.Get(ctx, workitemid)
}

func (r workitemRepositoryImpl) modifyWorkItem(ctx context.Context, workitem workItemModel) (*ent.Workitem, error) {
	updateBuilder := r.entClient.Workitem.UpdateOneID(workitem.ID)
	if workitem.Day != "" {
		updateBuilder = updateBuilder.SetDay(workitem.Day)
	}
	if workitem.StartTime != 0 {
		updateBuilder = updateBuilder.SetStartTime(workitem.StartTime)
	}
	if workitem.EndTime != 0 {
		updateBuilder = updateBuilder.SetEndTime(workitem.EndTime)
	}
	if (workitem.Location != uuid.UUID{}) {
		updateBuilder = updateBuilder.SetLocationID(workitem.Location)
	}
	if (workitem.Project != uuid.UUID{}) {
		updateBuilder = updateBuilder.SetProjectID(workitem.Project)
	}
	return updateBuilder.Save(ctx)
}

func (r workitemRepositoryImpl) deleteWorkItem(ctx context.Context, workitemid uuid.UUID) error {
	return r.entClient.Workitem.DeleteOneID(workitemid).Exec(ctx)
}
