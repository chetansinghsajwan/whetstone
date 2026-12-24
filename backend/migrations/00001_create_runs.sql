-- +goose Up
create table runs (
    id uuid primary key,
    started_at timestamptz not null,
    git_commit text not null,
    git_dirty boolean not null,
    model text not null,
    judge_model text not null,
    repeats integer not null check (repeats >= 1),
    usd_inr numeric,
    rate_date date,
    stored_at timestamptz not null default now()
);

create table case_runs (
    id uuid primary key,
    run_id uuid not null references runs (id) on delete cascade,
    skill text not null,
    skill_hash text not null,
    case_name text not null,
    case_hash text not null,
    repeat integer not null check (repeat >= 1),
    passed boolean not null,
    error text not null default '',
    answer text,
    input_tokens bigint not null,
    cache_write_tokens bigint not null,
    cache_read_tokens bigint not null,
    output_tokens bigint not null,
    cost_usd numeric not null,
    cost_inr numeric,
    duration_seconds double precision not null,
    detail jsonb not null
);

create index runs_by_start on runs (started_at desc);
create index case_runs_by_run on case_runs (run_id);
create index case_runs_by_skill on case_runs (skill, case_name, skill_hash);

-- +goose Down
drop table case_runs;
drop table runs;
