create type node_status as enum ('active', 'maintenance');
create type allocation_status as enum ('reserved', 'expired', 'cancelled', 'allocated', 'released');

CREATE TABLE nodes (
    id uuid primary key,
    name text not null,

    capacity_cpu int not null,
    capacity_ram int not null,
    capacity_disk int not null,

    used_cpu int not null default 0,
    used_ram int not null default 0,
    used_disk int not null default 0,

    status node_status not null,

    created_at timestamptz not null default now(),
    updated_at timestamptz not null default now(),

    -- Capacity invariants
    constraint nodes_capacity_cpu_non_negative check (capacity_cpu >= 0),
    constraint nodes_capacity_ram_non_negative check (capacity_ram >= 0),
    constraint nodes_capacity_disk_non_negative check (capacity_disk >= 0),

    -- Usage invariants
    constraint nodes_used_cpu_non_negative check (used_cpu >= 0),
    constraint nodes_used_ram_non_negative check (used_ram >= 0),
    constraint nodes_used_disk_non_negative check (used_disk >= 0),

    -- Capacity limits
    constraint nodes_cpu_capacity_exceeded check (used_cpu <= capacity_cpu),
    constraint nodes_ram_capacity_exceeded check (used_ram <= capacity_ram),
    constraint nodes_disk_capacity_exceeded check (used_disk <= capacity_disk)
);

CREATE TABLE tenants (
    id uuid primary key,
    name text not null,

    quota_cpu int not null,
    quota_ram int not null,
    quota_disk int not null,

    used_cpu int not null default 0,
    used_ram int not null default 0,
    used_disk int not null default 0,

    created_at timestamptz not null default now(),
    updated_at timestamptz not null default now(),

    -- Quota invariants
    constraint tenants_quota_cpu_non_negative check (quota_cpu >= 0),
    constraint tenants_quota_ram_non_negative check (quota_ram >= 0),
    constraint tenants_quota_disk_non_negative check (quota_disk >= 0),

    -- Usage invariants
    constraint tenants_used_cpu_non_negative check (used_cpu >= 0),
    constraint tenants_used_ram_non_negative check (used_ram >= 0),
    constraint tenants_used_disk_non_negative check (used_disk >= 0),

    -- Quota limits
    constraint tenants_cpu_quota_exceeded check (used_cpu <= quota_cpu),
    constraint tenants_ram_quota_exceeded check (used_ram <= quota_ram),
    constraint tenants_disk_quota_exceeded check (used_disk <= quota_disk)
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