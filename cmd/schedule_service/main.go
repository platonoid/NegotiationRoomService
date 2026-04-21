package main

import (
	"context"
	"log"
	"net/http"
	"os"

	"negotiation_room_service/internal/application"
	"negotiation_room_service/internal/auth"
	"negotiation_room_service/internal/domain/user"
	"negotiation_room_service/internal/persistence/postgres"
	presentationhttp "negotiation_room_service/internal/presentation/http"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

func main() {
	address := ":8080"

	databaseURL := os.Getenv("DATABASE_URL")

	pool, err := pgxpool.New(context.Background(), databaseURL)
	if err != nil {
		log.Fatal(err)
	}
	defer pool.Close()

	userRepository := postgres.NewUserRepository(pool)
	if err := ensureDummyUsers(userRepository); err != nil {
		log.Fatal(err)
	}

	roomRepository := postgres.NewRoomRepository(pool)
	scheduleRepository := postgres.NewScheduleRepository(pool)
	slotRepository := postgres.NewSlotRepository(pool)
	bookingRepository := postgres.NewBookingRepository(pool)

	roomService := application.NewRoomService(roomRepository)
	scheduleService := application.NewScheduleService(roomRepository, scheduleRepository, slotRepository)
	slotService := application.NewSlotService(roomRepository, scheduleRepository, slotRepository, bookingRepository, *scheduleService)
	bookingService := application.NewBookingService(bookingRepository, slotRepository)
	userService := application.NewUserService(userRepository, *roomService, *scheduleService, *slotService, *bookingService)

	server := presentationhttp.NewServer(userService)
	if err := http.ListenAndServe(address, server.Handler()); err != nil {
		log.Fatal(err)
	}
}

func ensureDummyUsers(users postgres.UserRepository) error {
	if err := ensureDummyUser(users, auth.DummyAdminID, "admin@example.com", user.RoleAdmin); err != nil {
		return err
	}

	return ensureDummyUser(users, auth.DummyUserID, "user@example.com", user.RoleUser)
}

func ensureDummyUser(users postgres.UserRepository, id uuid.UUID, email string, role user.Role) error {
	entity, err := users.GetByID(id)
	if err == nil {
		entity.Email = email
		entity.Role = role
		return users.Update(entity)
	}
	if err != postgres.ErrNotFound {
		return err
	}

	return users.Create(user.New(id, email, "", role))
}
