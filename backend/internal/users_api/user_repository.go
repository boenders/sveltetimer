package usersapi

import (
	"context"
	"log"

	"github.com/boeders/svelte-timer-backend/ent"
	"github.com/boeders/svelte-timer-backend/ent/user"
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
		SetWorktime("08:00").
		SetBreaktime("00:30").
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
		SetColor("550000").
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
		SetColor("550000").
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
	user, err := r.entClient.User.Query().
		WithProjects().
		WithLocations().
		WithCurrentLocation().
		WithCurrentProject().
		Where(user.ID(userid)).
		First(ctx)
	if err != nil {
		return nil, err
	}
	return user, nil
}

func (r userRepositoryImpl) modifyUser(ctx context.Context, user userModel) (*ent.User, error) {
	updateBuilder := r.entClient.User.UpdateOneID(user.ID)
	if user.Worktime != "" {
		updateBuilder = updateBuilder.SetWorktime(user.Worktime)
	}
	if user.Breaktime != "" {
		updateBuilder = updateBuilder.SetBreaktime(user.Breaktime)
	}
	if user.Workdays != 0 {
		updateBuilder = updateBuilder.SetWorkdays(user.Workdays)
	}
	return updateBuilder.Save(ctx)
}

func (r userRepositoryImpl) deleteUser(ctx context.Context, userid string) error {
	return r.entClient.User.DeleteOneID(userid).Exec(ctx)
}
