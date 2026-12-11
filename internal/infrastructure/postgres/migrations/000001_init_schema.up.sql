create type node_status as enum ('active', 'maintenance');
create type allocation_status as enum ('reserved', 'expired', 'cancelled', 'allocated', 'released');

create table nodes (
    id uuid primary key,
    name text not null,
    capacity_cpu int not null check (capacity_cpu >= 0),
    capacity_ram int not null check (capacity_ram >= 0),
    capacity_disk int not null check (capacity_disk >= 0),
    used_cpu int not null check (used_cpu >= 0 and used_cpu <= capacity_cpu),
    used_ram int not null check (used_ram >= 0 and used_ram <= capacity_ram),
    used_disk int not null check (used_disk >= 0 and used_disk <= capacity_disk),
    status node_status not null,
    created_at timestamptz not null default now(),
    updated_at timestamptz not null default now()
);

create table tenants (
    id uuid primary key,
    name text not null,
    quota_cpu int not null check (quota_cpu >= 0),
    quota_ram int not null check (quota_ram >= 0),
    quota_disk int not null check (quota_disk >= 0),
    used_cpu int not null check (used_cpu >= 0 and used_cpu <= quota_cpu),
    used_ram int not null check (used_ram >= 0 and used_ram <= quota_ram),
    used_disk int not null check (used_disk >= 0 and used_disk <= quota_disk),
    created_at timestamptz not null default now(),
    updated_at timestamptz not null default now()
);

create table allocations (
    id uuid primary key,
    tenant_id uuid not null references tenants(id) on delete restrict,
    node_id uuid not null references nodes(id) on delete restrict,
    cpu int not null check (cpu >= 0),
    ram int not null check (ram >= 0),
    disk int not null check (disk >= 0),
    status allocation_status not null,
    expires_at timestamptz not null,
    created_at timestamptz not null default now(),
    check (cpu > 0 or ram > 0 or disk > 0)
);

create table idempotency_records (
    id uuid primary key,
    operation text not null,
    key text not null,
    request_hash text not null,
    response_body jsonb not null,
    response_status int not null,
    created_at timestamptz not null default now(),
    unique(operation, key)
);

create table outbox_events (
    id uuid primary key,
    aggregate_id uuid not null,
    event_type text not null,
    payload jsonb not null,
    attempts int not null check (attempts >= 0),
    next_attempt_at timestamptz not null default now(),
    published_at timestamptz,
    created_at timestamptz not null default now()
);