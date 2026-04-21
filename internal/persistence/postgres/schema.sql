create table if not exists users (
    id uuid primary key,
    email text not null unique,
    password_hash text not null,
    role text not null,
    registered_at timestamptz null
);

create table if not exists rooms (
    id uuid primary key,
    name text not null,
    description text null,
    capacity integer null,
    created_at timestamptz null
);

create table if not exists schedules (
    id uuid primary key,
    room_id uuid not null unique references rooms(id) on delete cascade,
    days_of_week integer[] not null,
    start_time text not null,
    end_time text not null
);

create table if not exists slots (
    id uuid primary key,
    room_id uuid not null references rooms(id) on delete cascade,
    schedule_id uuid not null references schedules(id) on delete cascade,
    starts_at timestamptz not null,
    ends_at timestamptz not null,
    unique (room_id, starts_at, ends_at),
    unique (schedule_id, starts_at)
);

create table if not exists bookings (
    id uuid primary key,
    user_id uuid not null references users(id) on delete cascade,
    slot_id uuid not null references slots(id) on delete cascade,
    status text not null,
    created_at timestamptz null
);

create index if not exists idx_slots_room_starts_at on slots(room_id, starts_at);
create index if not exists idx_slots_schedule_starts_at on slots(schedule_id, starts_at);
create index if not exists idx_bookings_slot_status on bookings(slot_id, status);
create index if not exists idx_bookings_user_id on bookings(user_id);
