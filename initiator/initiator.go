package initiator

import (
	"fmt"

	"readydish-backend/platform/logger"
)

type Initiator struct {
	Config      *Config
	Logger      *logger.Logger
	Persistance *Persistence
	Postgres    *Postgres
	Services    *Services
	Handler     *Handlers
	Router      Router
}

func New() (*Initiator, error) {
	config, err := LoadConfig()  
	if err != nil {
		return nil, err 
	} 
	
	appLogger := logger.New() 

	postgres, err := NewPostgres(config, appLogger)
	if err != nil {
		return nil, err
	}

	// Run database migrations
	if err := RunMigrations(postgres.DB, appLogger); err != nil {
		return nil, fmt.Errorf("failed to run migrations: %w", err)
	}

	persistence := NewPersistence(postgres, appLogger)

	services := NewServices(persistence, config) 

	handlers := NewHandlers(services, config, appLogger) 

	router := NewRouter(handlers, config) 

	return &Initiator{
		Config:      config,
		Logger:      appLogger,
		Persistance: persistence, 
		Postgres:    postgres,
		Services:    services,
		Handler:     handlers,
		Router:      router,
	}, nil
}

func (i *Initiator) Close() error {
	return i.Postgres.Close() 
}
