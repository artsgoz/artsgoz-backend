package rest

import (
	"github.com/gofiber/fiber/v3"

	"github.com/artsgoz/artsgoz-backend/internal/modules/contact/application"
	"github.com/artsgoz/artsgoz-backend/internal/platform/apperr"
	"github.com/artsgoz/artsgoz-backend/internal/platform/auth"
)

type ContactHandler struct {
	submit       *application.SubmitContact
	list         *application.ListContacts
	get          *application.GetContact
	updateStatus *application.UpdateContactStatus
	delete       *application.DeleteContact
}

func NewContactHandler(
	submit *application.SubmitContact,
	list *application.ListContacts,
	get *application.GetContact,
	updateStatus *application.UpdateContactStatus,
	deleteUC *application.DeleteContact,
) *ContactHandler {
	return &ContactHandler{
		submit:       submit,
		list:         list,
		get:          get,
		updateStatus: updateStatus,
		delete:       deleteUC,
	}
}

func (h *ContactHandler) Submit(c fiber.Ctx) error {
	var in application.SubmitContactInput
	if err := c.Bind().Body(&in); err != nil {
		return apperr.Validation("invalid request body", err.Error())
	}

	if uid := auth.UserIDFromContext(c); uid != "" {
		in.UserID = &uid
	}

	out, err := h.submit.Execute(c.Context(), in)
	if err != nil {
		return err
	}

	return c.Status(fiber.StatusCreated).JSON(fiber.Map{
		"success": true,
		"data":    out,
	})
}

func (h *ContactHandler) List(c fiber.Ctx) error {
	var in application.ListContactsInput
	if err := c.Bind().Query(&in); err != nil {
		return apperr.Validation("invalid query params", err.Error())
	}

	out, err := h.list.Execute(c.Context(), in)
	if err != nil {
		return err
	}

	return c.JSON(fiber.Map{
		"success": true,
		"data":    out,
	})
}

func (h *ContactHandler) Get(c fiber.Ctx) error {
	out, err := h.get.Execute(c.Context(), c.Params("id"))
	if err != nil {
		return err
	}

	return c.JSON(fiber.Map{
		"success": true,
		"data":    out,
	})
}

func (h *ContactHandler) UpdateStatus(c fiber.Ctx) error {
	var in application.UpdateContactStatusInput
	if err := c.Bind().Body(&in); err != nil {
		return apperr.Validation("invalid request body", err.Error())
	}

	in.ID = c.Params("id")
	in.AdminID = auth.UserIDFromContext(c)

	out, err := h.updateStatus.Execute(c.Context(), in)
	if err != nil {
		return err
	}

	return c.JSON(fiber.Map{
		"success": true,
		"data":    out,
	})
}

func (h *ContactHandler) Delete(c fiber.Ctx) error {
	in := application.DeleteContactInput{
		ID:      c.Params("id"),
		AdminID: auth.UserIDFromContext(c),
	}

	if err := h.delete.Execute(c.Context(), in); err != nil {
		return err
	}

	return c.JSON(fiber.Map{
		"success": true,
		"message": "Contact submission deleted successfully",
	})
}
