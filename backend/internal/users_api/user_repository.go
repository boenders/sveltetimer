package usersapi

import (
	"context"
	"log"
	"sync"

	"entgo.io/ent/dialect/sql"
	"github.com/boeders/svelte-timer-backend/ent"
	"github.com/boeders/svelte-timer-backend/ent/project"
	"github.com/boeders/svelte-timer-backend/ent/user"
	"github.com/boeders/svelte-timer-backend/ent/workitem"
	"github.com/google/uuid"
)

func NewRepository(client *ent.Client) interface {
	userRepository
	verifiableUserRepository
} {
	return userRepositoryImpl{client}
}

type userRepositoryImpl struct {
	entClient *ent.Client
}

func (r userRepositoryImpl) createUser(ctx context.Context, userid string) (*ent.User, error) {
	transaction, err := r.entClient.Tx(ctx)
	if err != nil {
		return nil, err
	}
	client := transaction.Client()

	log.Println("Beginning user creation transaction")

	_, err = client.User.
		Create().
		SetID(userid).
		SetWorktime(1000 * 60 * 60 * 8).
		SetBreaktime(1000 * 60 * 30).
		SetWorkdays(5).
		SetAnonymousUser(true).
		Save(ctx)

	if err != nil {
		transaction.Rollback()
		return nil, err
	}

	log.Println("Created initial user")

	project, err := client.Project.Create().
		SetName("Default").
		SetColor("A29BFE").
		SetIcon("hardware-rounded").
		SetOwnerID(userid).
		Save(ctx)

	if err != nil {
		transaction.Rollback()
		return nil, err
	}

	log.Println("Created initial project")

	location, err := client.Location.Create().
		SetName("Office").
		SetColor("FDCB6E").
		SetIcon("domain-rounded").
		SetPublic(false).
		SetOwnerID(userid).
		Save(ctx)

	if err != nil {
		transaction.Rollback()
		return nil, err
	}

	log.Println("Created initial location")

	user, err := client.User.UpdateOneID(userid).
		SetCurrentProject(project).
		SetCurrentLocation(location).
		Save(ctx)

	if err != nil {
		transaction.Rollback()
		return nil, err
	}

	log.Println("Completed user creation")

	err = transaction.Commit()
	if err != nil {
		return nil, err
	}
	return user, nil
}

func (r userRepositoryImpl) verifyUser(ctx context.Context, userid string) error {
	_, err := r.entClient.User.UpdateOneID(userid).SetAnonymousUser(false).Save(ctx)
	return err
}

func (r userRepositoryImpl) getUser(ctx context.Context, userid string) (*ent.User, error) {
	var wg sync.WaitGroup

	wg.Add(2)
	var queriedUser *ent.User
	var err error
	var result []struct {
		ProjectID     uuid.UUID `json:"project_id"`
		TotalDuration int       `json:"total_duration"`
		DaysWorked    int       `json:"total_days"`
	}

	go func() {
		queriedUser, err = r.entClient.User.Query().
			WithProjects().
			WithLocations().
			WithCurrentLocation().
			WithCurrentProject().
			Where(user.ID(userid)).
			First(ctx)
		wg.Done()
	}()

	go func() {
		err = r.entClient.Workitem.
			Query().
			Where(
				workitem.ItemtypeEQ(workitem.ItemtypeWork),
				workitem.EndTimeNotNil(),
				workitem.HasProjectWith(project.HasOwnerWith(user.ID(userid))),
			).
			GroupBy(workitem.FieldProjectID).
			Aggregate(
				func(s *sql.Selector) string {
					query, _ := sql.Expr("SUM(end_time - start_time)").Query()
					return sql.As(
						query,
						"total_duration",
					)
				},
				func(s *sql.Selector) string {
					t := sql.Table(workitem.Table)
					return sql.As(
						sql.Count(sql.Distinct(t.C(workitem.FieldDay))),
						"total_days",
					)
				},
			).Scan(ctx, &result)
		wg.Done()
	}()

	wg.Wait()

	if err != nil {
		return nil, err
	}

	for _, project := range queriedUser.Edges.Projects {
		for _, result := range result {
			if result.ProjectID == project.ID {
				project.TimeWorked = result.TotalDuration
				project.DaysWorked = result.DaysWorked
			}
		}
	}

	return queriedUser, nil
}

func (r userRepositoryImpl) modifyUser(ctx context.Context, user userModel) (*ent.User, error) {
	updateBuilder := r.entClient.User.UpdateOneID(user.ID)
	updateBuilder = updateBuilder.SetWorktime(user.Worktime)
	updateBuilder = updateBuilder.SetBreaktime(user.Breaktime)
	if user.Workdays != 0 {
		updateBuilder = updateBuilder.SetWorkdays(user.Workdays)
	}
	return updateBuilder.Save(ctx)
}

func (r userRepositoryImpl) deleteUser(ctx context.Context, userid string) error {
	return r.entClient.User.DeleteOneID(userid).Exec(ctx)
}
