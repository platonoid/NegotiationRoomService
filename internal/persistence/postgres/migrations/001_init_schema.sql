--liquibase formatted sql

--changeset author:create_users_table
CREATE TABLE IF NOT EXISTS users (
    id UUID PRIMARY KEY,
    email TEXT NOT NULL UNIQUE,
    password_hash TEXT NOT NULL,
    role TEXT NOT NULL,
    registered_at TIMESTAMPTZ NULL
);
--rollback DROP TABLE IF EXISTS users;

--changeset author:create_rooms_table
CREATE TABLE IF NOT EXISTS rooms (
    id UUID PRIMARY KEY,
    name TEXT NOT NULL,
    description TEXT NULL,
    capacity INTEGER NULL,
    created_at TIMESTAMPTZ NULL
);
--rollback DROP TABLE IF EXISTS rooms;

--changeset author:create_schedules_table
CREATE TABLE IF NOT EXISTS schedules (
    id UUID PRIMARY KEY,
    room_id UUID NOT NULL UNIQUE REFERENCES rooms(id) ON DELETE CASCADE,
    days_of_week INTEGER[] NOT NULL,
    start_time TEXT NOT NULL,
    end_time TEXT NOT NULL
);
--rollback DROP TABLE IF EXISTS schedules;

--changeset author:create_slots_table
CREATE TABLE IF NOT EXISTS slots (
    id UUID PRIMARY KEY,
    room_id UUID NOT NULL REFERENCES rooms(id) ON DELETE CASCADE,
    schedule_id UUID NOT NULL REFERENCES schedules(id) ON DELETE CASCADE,
    starts_at TIMESTAMPTZ NOT NULL,
    ends_at TIMESTAMPTZ NOT NULL,
    UNIQUE (room_id, starts_at, ends_at),
    UNIQUE (schedule_id, starts_at)
);
--rollback DROP TABLE IF EXISTS slots;

--changeset author:create_bookings_table
CREATE TABLE IF NOT EXISTS bookings (
    id UUID PRIMARY KEY,
    user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    slot_id UUID NOT NULL REFERENCES slots(id) ON DELETE CASCADE,
    status TEXT NOT NULL,
    created_at TIMESTAMPTZ NULL
);
--rollback DROP TABLE IF EXISTS bookings;

--changeset author:create_idx_slots_room_starts_at
CREATE INDEX IF NOT EXISTS idx_slots_room_starts_at ON slots(room_id, starts_at);
--rollback DROP INDEX IF EXISTS idx_slots_room_starts_at;

--changeset author:create_idx_slots_schedule_starts_at
CREATE INDEX IF NOT EXISTS idx_slots_schedule_starts_at ON slots(schedule_id, starts_at);
--rollback DROP INDEX IF EXISTS idx_slots_schedule_starts_at;

--changeset author:create_idx_bookings_slot_status
CREATE INDEX IF NOT EXISTS idx_bookings_slot_status ON bookings(slot_id, status);
--rollback DROP INDEX IF EXISTS idx_bookings_slot_status;

--changeset author:create_idx_bookings_user_id
CREATE INDEX IF NOT EXISTS idx_bookings_user_id ON bookings(user_id);
--rollback DROP INDEX IF EXISTS idx_bookings_user_id;
