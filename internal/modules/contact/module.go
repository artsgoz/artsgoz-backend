package contact

import (
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/artsgoz/artsgoz-backend/internal/modules/contact/application"
	pgrepo "github.com/artsgoz/artsgoz-backend/internal/modules/contact/infrastructure/persistence/postgres"
	"github.com/artsgoz/artsgoz-backend/internal/modules/contact/interface/rest"
)

type Module struct {
	Handler *rest.ContactHandler
}

func New(pool *pgxpool.Pool) *Module {
	repo := pgrepo.NewContactRepository(pool)

	handler := rest.NewContactHandler(
		application.NewSubmitContact(repo),
		application.NewListContacts(repo),
		application.NewGetContact(repo),
		application.NewUpdateContactStatus(repo),
		application.NewDeleteContact(repo),
	)

	return &Module{Handler: handler}
}
