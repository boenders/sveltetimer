package workitemsapi

import (
	"context"
	"errors"
	"fmt"

	"entgo.io/ent/dialect/sql"
	"github.com/boeders/svelte-timer-backend/ent"
	"github.com/boeders/svelte-timer-backend/ent/project"
	"github.com/boeders/svelte-timer-backend/ent/user"
	entWorkitem "github.com/boeders/svelte-timer-backend/ent/workitem"
	"github.com/google/uuid"
)

func NewRepository(client *ent.Client) workitemRepository {
	return workitemRepositoryImpl{client}
}

type workitemRepositoryImpl struct {
	entClient *ent.Client
}

func (r workitemRepositoryImpl) createWorkItem(ctx context.Context, newWorkitem workItemModel, userid string) (*ent.Workitem, error) {
	workitems, err := r.entClient.Workitem.Query().
		Where(
			entWorkitem.HasProjectWith(project.HasOwnerWith(user.ID(userid))),
			entWorkitem.Day(newWorkitem.Day),
		).
		Order(entWorkitem.ByStartTime(sql.OrderAsc())).
		All(ctx)
	if err != nil {
		return nil, fmt.Errorf("could not get workitems before creating new workitem: %w", err)
	}
	tx, err := r.entClient.Tx(ctx)
	if err != nil {
		tx.Rollback()
		return nil, fmt.Errorf("could not create transaction: %w", err)
	}
	if len(workitems) > 0 && workitems[len(workitems)-1].EndTime != newWorkitem.StartTime {
		if workitems[len(workitems)-1].EndTime == 0 {
			tx.Rollback()
			return nil, errors.New("last workitem is not finished")
		}

		_, err := tx.Client().Workitem.Create().
			SetDay(newWorkitem.Day).
			SetStartTime(workitems[len(workitems)-1].EndTime).
			SetEndTime(newWorkitem.StartTime).
			SetItemtype(entWorkitem.ItemtypeBreak).
			SetLocationID(workitems[len(workitems)-1].LocationID).
			SetProjectID(workitems[len(workitems)-1].ProjectID).
			Save(ctx)
		if err != nil {
			tx.Rollback()
			return nil, fmt.Errorf("could not create break workitem: %w", err)
		}
	}

	creationBuilder := tx.Client().Workitem.
		Create().
		SetDay(newWorkitem.Day).
		SetStartTime(newWorkitem.StartTime).
		SetItemtype(newWorkitem.ItemType).
		SetLocationID(newWorkitem.Location).
		SetProjectID(newWorkitem.Project)
	if newWorkitem.EndTime != 0 {
		creationBuilder.SetEndTime(newWorkitem.EndTime)
	}
	workitem, err := creationBuilder.Save(ctx)
	if err != nil {
		tx.Rollback()
		return nil, fmt.Errorf("could not create workitem: %w", err)
	}
	err = tx.Commit()
	if err != nil {
		tx.Rollback()
		return nil, fmt.Errorf("could not commit transaction: %w", err)
	}
	return workitem, nil
}

func (r workitemRepositoryImpl) getWorkItems(ctx context.Context, userid string, start int, count int) ([]*ent.Workitem, error) {
	return r.entClient.Workitem.Query().
		Where(entWorkitem.HasProjectWith(project.HasOwnerWith(user.ID(userid)))).
		Offset(start).
		Limit(count).
		All(ctx)
}

func (r workitemRepositoryImpl) getWorkItemsOn(ctx context.Context, userid string, day string) ([]*ent.Workitem, error) {
	return r.entClient.Workitem.Query().
		Where(entWorkitem.HasProjectWith(project.HasOwnerWith(user.ID(userid)))).
		Where(entWorkitem.Day(day)).
		All(ctx)
}

func (r workitemRepositoryImpl) getWorkItemsBetween(ctx context.Context, userid string, start int, end int) ([]*ent.Workitem, error) {
	return r.entClient.Workitem.Query().
		Where(entWorkitem.HasProjectWith(project.HasOwnerWith(user.ID(userid)))).
		Where(entWorkitem.StartTimeGTE(start)).
		Where(entWorkitem.StartTimeLTE(end)).
		All(ctx)
}

func (r workitemRepositoryImpl) getWorkItem(ctx context.Context, workitemid uuid.UUID) (*ent.Workitem, error) {
	return r.entClient.Workitem.Get(ctx, workitemid)
}

func (r workitemRepositoryImpl) modifyWorkItem(ctx context.Context, workitem workItemModel, userid string) (*ent.Workitem, error) {
	if workitem.StartTime > workitem.EndTime {
		return nil, fmt.Errorf(
			"update to workitem with id %q because the new endtime is before the new starttime",
			workitem.ID,
		)
	}
	workitems, err := r.entClient.Workitem.Query().
		Order(entWorkitem.ByStartTime(sql.OrderAsc())).
		Where(
			entWorkitem.Day(workitem.Day),
			entWorkitem.HasProjectWith(project.HasOwnerWith(user.ID(userid))),
		).
		All(ctx)
	if err != nil {
		return nil, fmt.Errorf("could not get workitems before modifying workitem: %w", err)
	}
	tx, err := r.entClient.Tx(ctx)
	if err != nil {
		tx.Rollback()
		return nil, fmt.Errorf("could not create transaction: %w", err)
	}
	var resultitem *ent.Workitem
	for i := range workitems {
		if i < len(workitems)-1 && workitems[i+1].ID == workitem.ID {
			if workitem.StartTime <= workitems[i].StartTime {
				tx.Rollback()
				return nil, fmt.Errorf(
					"update to workitem with id %q not possible because its new starttime is before the previous items starttime",
					workitem.ID,
				)
			}

			workitems[i].EndTime = workitem.StartTime
			_, err = modifyWorkItemWithClient(ctx, workitems[i], tx.Client())
			if err != nil {
				tx.Rollback()
				return nil, fmt.Errorf("could not modify workitem (previous): %w", err)
			}
		} else if workitems[i].ID == workitem.ID {
			workitems[i].StartTime = workitem.StartTime
			workitems[i].EndTime = workitem.EndTime
			workitems[i].LocationID = workitem.Location
			workitems[i].ProjectID = workitem.Project
			resultitem, err = modifyWorkItemWithClient(ctx, workitems[i], tx.Client())
			if err != nil {
				tx.Rollback()
				return nil, fmt.Errorf("could not modify workitem (selected): %w", err)
			}
			if i == len(workitems)-1 {
				break
			}
			if workitems[i+1].EndTime <= workitem.EndTime {
				tx.Rollback()
				return nil, fmt.Errorf(
					"update to workitem with id %q not possible because its new endtime is after the next items endtime",
					workitem.ID,
				)
			}

			workitems[i+1].StartTime = workitem.EndTime
			_, err = modifyWorkItemWithClient(ctx, workitems[i+1], tx.Client())
			if err != nil {
				tx.Rollback()
				return nil, fmt.Errorf("could not modify workitem (next): %w", err)
			}
			break
		}
	}
	err = tx.Commit()
	if err != nil {
		tx.Rollback()
		return nil, fmt.Errorf("could not commit transaction: %w", err)
	}

	return resultitem, nil
}

func (r workitemRepositoryImpl) deleteWorkItem(ctx context.Context, workitemid uuid.UUID, userid string) error {
	workitem, err := r.entClient.Workitem.Get(ctx, workitemid)
	if err != nil {
		return fmt.Errorf("could not get workitem to delete before deleting workitem: %w", err)
	}
	workitems, err := r.entClient.Workitem.Query().
		Where(
			entWorkitem.HasProjectWith(project.HasOwnerWith(user.ID(userid))),
			entWorkitem.Day(workitem.Day),
		).
		Order(entWorkitem.ByStartTime(sql.OrderAsc())).
		All(ctx)
	if err != nil {
		return fmt.Errorf("could not get workitems on same day as item to delete: %w", err)
	}
	tx, err := r.entClient.Tx(ctx)
	if err != nil {
		tx.Rollback()
		return fmt.Errorf("could not create transaction: %w", err)
	}

	// All possible delete scenarios:
	// 1. null - work - null
	// 2. null - work - break
	// 3. null - work - work
	// 4. break - work - null
	// 5. break - work - break
	// 6. break - work - work
	// 7. work - work - null
	// 8. work - work - break
	// 9. work - work - work

	for i, workitem := range workitems {
		if workitem.ID != workitemid {
			continue
		}

		// delete the workitem requested for deletion.
		err = tx.Client().Workitem.DeleteOneID(workitem.ID).Exec(ctx)
		if err != nil {
			tx.Rollback()
			return fmt.Errorf("could not delete workitem (selected): %w", err)
		}

		// Continue with cleanup of workitems around the deleted one.
		// If it the first item check wether it is followed by a break.
		// Handling of cases:
		// 1. null - work - null
		// 2. null - work - break
		// 3. null - work - work
		if i == 0 {
			// If the next item is a break, delete it and finish.
			if i < len(workitems)-1 && workitems[i+1].Itemtype == entWorkitem.ItemtypeBreak {
				err = tx.Client().Workitem.DeleteOneID(workitems[i+1].ID).Exec(ctx)
				if err != nil {
					tx.Rollback()
					return fmt.Errorf("could not delete break item after workitem when workitem is first item: %w", err)
				}
			}
			// Otherwise finish immediately.
			break
		}

		// Handling of cases:
		// 4. break - work - null
		// 5. break - work - break
		// 6. break - work - work
		if workitems[i-1].Itemtype == entWorkitem.ItemtypeBreak {
			// If there is no next item, delete the break and finish.
			if i == len(workitems)-1 {
				err = tx.Client().Workitem.DeleteOneID(workitems[i-1].ID).Exec(ctx)
				if err != nil {
					tx.Rollback()
					return fmt.Errorf("could not delete break item before workitem: %w", err)
				}
				break
			}

			// If the next item is a break, delete it and finish.
			if workitems[i+1].Itemtype == entWorkitem.ItemtypeBreak {
				workitems[i-1].EndTime = workitems[i+1].EndTime
				err = tx.Client().Workitem.DeleteOneID(workitems[i+1].ID).Exec(ctx)
				if err != nil {
					tx.Rollback()
					return fmt.Errorf("could not delete break item after workitem: %w", err)
				}
			} else {
				workitems[i-1].EndTime = workitems[i+1].StartTime
			}

			_, err = modifyWorkItemWithClient(ctx, workitems[i-1], tx.Client())
			if err != nil {
				tx.Rollback()
				return fmt.Errorf("could not modify workitem before deleted workitem: %w", err)
			}
			break
		}

		// Handling of case: 7. work - work - null
		if i == len(workitems)-1 {
			break
		}

		// Handling of case: 8. work - work - break
		workitems[i+1].StartTime = workitems[i-1].EndTime
		_, err = modifyWorkItemWithClient(ctx, workitems[i+1], tx.Client())
		if err != nil {
			tx.Rollback()
			return fmt.Errorf("could not modify workitem after deleted workitem: %w", err)
		}
		break
	}

	err = tx.Commit()
	if err != nil {
		tx.Rollback()
		return fmt.Errorf("could not commit transaction: %w", err)
	}
	return nil
}

func modifyWorkItemWithClient(ctx context.Context, workitem *ent.Workitem, client *ent.Client) (*ent.Workitem, error) {
	return client.Workitem.UpdateOneID(workitem.ID).
		SetStartTime(workitem.StartTime).
		SetEndTime(workitem.EndTime).
		SetLocationID(workitem.LocationID).
		SetProjectID(workitem.ProjectID).
		Save(ctx)
}
