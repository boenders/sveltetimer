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

func (r workitemRepositoryImpl) createWorkItem(workitem workItemModel) (*ent.Workitem, error) {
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
		Save(context.Background())
}

func (r workitemRepositoryImpl) getWorkItems(userid uuid.UUID, start int, count int) ([]*ent.Workitem, error) {
	return r.entClient.Workitem.Query().
		Where(workitem.HasProjectWith(project.HasOwnerWith(user.ID(userid)))).
		Offset(start).
		Limit(count).
		All(context.Background())
}

func (r workitemRepositoryImpl) getWorkItem(workitemid uuid.UUID) (*ent.Workitem, error) {
	return r.entClient.Workitem.Get(context.Background(), workitemid)
}

func (r workitemRepositoryImpl) modifyWorkItem(workitem workItemModel) (*ent.Workitem, error) {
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
	return updateBuilder.Save(context.Background())
}

func (r workitemRepositoryImpl) deleteWorkItem(workitemid uuid.UUID) error {
	return r.entClient.Workitem.DeleteOneID(workitemid).Exec(context.Background())
}
