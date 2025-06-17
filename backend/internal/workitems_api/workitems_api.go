package workitemsapi

import (
	"context"
	"log"
	"strconv"

	"github.com/boeders/svelte-timer-backend/ent"
	"github.com/boeders/svelte-timer-backend/ent/workitem"
	"github.com/boeders/svelte-timer-backend/internal/utils"
	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
)

func New(r fiber.Router, repository workitemRepository) workItemsApi {
	workItemsApi := workItemsApi{repository}
	r.Get("/", workItemsApi.getWorkItems)
	r.Post("/", workItemsApi.createWorkItem)
	r.Get("/day/:day", workItemsApi.getWorkItemsOn)
	r.Get("/between", workItemsApi.getWorkItemsBetween)
	r.Get("/:workitemid", workItemsApi.getWorkItem)
	r.Put("/:workitemid", workItemsApi.modifyWorkItem)
	r.Delete("/:workitemid", workItemsApi.deleteWorkItem)
	return workItemsApi
}

type workItemsApi struct {
	repository workitemRepository
}

func (w workItemsApi) getWorkItems(c *fiber.Ctx) error {
	valid, err := utils.ValidateSession(c)
	if !valid {
		return err
	}

	userid := c.Params("userid")
	startindex, err := strconv.Atoi(c.Query("startindex", "0"))
	if err != nil {
		log.Println("Could not parse startindex to int", c.Query("startindex"))
		return err
	}
	count, err := strconv.Atoi(c.Query("count", "10"))
	if err != nil {
		log.Println("Could not parse count to int", c.Query("count"))
		return err
	}
	workitems, err := w.repository.getWorkItems(c.Context(), userid, startindex, count)
	if err != nil {
		log.Println("Could not retrieve workitems for user", userid, err)
		return err
	}
	return c.Status(200).JSON(workitems)
}
func (w workItemsApi) getWorkItemsOn(c *fiber.Ctx) error {
	valid, err := utils.ValidateSession(c)
	if !valid {
		return err
	}

	userid := c.Params("userid")
	day := c.Params("day")
	workitems, err := w.repository.getWorkItemsOn(c.Context(), userid, day)
	if err != nil {
		log.Println("Could not retrieve workitems for user", userid, day, err)
		return err
	}
	return c.Status(200).JSON(workitems)
}
func (w workItemsApi) getWorkItemsBetween(c *fiber.Ctx) error {
	valid, err := utils.ValidateSession(c)
	if !valid {
		return err
	}

	userid := c.Params("userid")
	start, err := strconv.Atoi(c.Query("start"))
	if err != nil {
		log.Println("Could not parse start to int", c.Query("start"), err)
		return err
	}
	end, err := strconv.Atoi(c.Query("end"))
	if err != nil {
		log.Println("Could not parse end to int", c.Query("end"), err)
		return err
	}
	workitems, err := w.repository.getWorkItemsBetween(c.Context(), userid, start, end)
	if err != nil {
		log.Println("Could not retrieve workitems for user", userid, start, end, err)
		return err
	}
	return c.Status(200).JSON(workitems)
}
func (w workItemsApi) createWorkItem(c *fiber.Ctx) error {
	valid, err := utils.ValidateSession(c)
	if !valid {
		return err
	}

	workitem := workItemModel{}
	if err := c.BodyParser(&workitem); err != nil {
		log.Println("Could not parse workitem", workitem, err)
		return err
	}
	workitemEntity, err := w.repository.createWorkItem(c.Context(), workitem, c.Params("userid"))
	if err != nil {
		log.Println("Could not create new workitem", workitem, err)
		return err
	}
	return c.Status(201).JSON(workitemEntity)
}
func (w workItemsApi) getWorkItem(c *fiber.Ctx) error {
	valid, err := utils.ValidateSession(c)
	if !valid {
		return err
	}

	workitemid, err := uuid.Parse(c.Params("workitemid"))
	if err != nil {
		log.Println("Could not parse workitemid to uuid", c.Params("workitemid"), err)
		return err
	}
	workitem, err := w.repository.getWorkItem(c.Context(), workitemid)
	if err != nil {
		log.Println("Could not retrieve workitem by id", workitemid, err)
		return err
	}
	return c.Status(200).JSON(workitem)
}
func (w workItemsApi) modifyWorkItem(c *fiber.Ctx) error {
	valid, err := utils.ValidateSession(c)
	if !valid {
		return err
	}

	workitemid, err := uuid.Parse(c.Params("workitemid"))
	if err != nil {
		log.Println("Could not parse workitemid to uuid", c.Params("workitemid"), err)
		return err
	}
	workitem := workItemModel{}
	if err := c.BodyParser(&workitem); err != nil {
		log.Println("Could not parse workitem", workitemid, err)
		return err
	}
	workitem.ID = workitemid
	workitemEntity, err := w.repository.modifyWorkItem(c.Context(), workitem, c.Params("userid"))
	if err != nil {
		log.Println("Could not modify workitem", workitem, err)
		return err
	}
	return c.Status(200).JSON(workitemEntity)
}
func (w workItemsApi) deleteWorkItem(c *fiber.Ctx) error {
	valid, err := utils.ValidateSession(c)
	if !valid {
		return err
	}

	workitemid, err := uuid.Parse(c.Params("workitemid"))
	if err != nil {
		log.Println("Could not parse workitemid to uuid", c.Params("workitemid"), err)
		return err
	}
	if err = w.repository.deleteWorkItem(c.Context(), workitemid, c.Params("userid")); err != nil {
		log.Println("Could not delete workitem", workitemid, err)
		return err
	}
	return c.SendStatus(200)
}

type workitemRepository interface {
	createWorkItem(ctx context.Context, workitem workItemModel, userid string) (*ent.Workitem, error)
	getWorkItems(ctx context.Context, userid string, start int, count int) ([]*ent.Workitem, error)
	getWorkItemsOn(ctx context.Context, userid string, day string) ([]*ent.Workitem, error)
	getWorkItemsBetween(ctx context.Context, userid string, start int, end int) ([]*ent.Workitem, error)
	getWorkItem(ctx context.Context, workitemid uuid.UUID) (*ent.Workitem, error)
	modifyWorkItem(ctx context.Context, workitem workItemModel, userid string) (*ent.Workitem, error)
	deleteWorkItem(ctx context.Context, workitemid uuid.UUID, userid string) error
}

type workItemModel struct {
	ID        uuid.UUID         `json:"id"`
	Day       string            `json:"day"`
	StartTime int               `json:"startTime"`
	EndTime   int               `json:"endTime,omitempty"`
	ItemType  workitem.Itemtype `json:"itemtype"`
	Location  uuid.UUID         `json:"locationId"`
	Project   uuid.UUID         `json:"projectId"`
}
