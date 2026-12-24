create schema if not exists lrn;

create table if not exists lrn.cards (
    id         uuid        primary key,
    rev        bigserial   not null,
    sub_id     uuid,
    kind       text        not null,
    body       jsonb       not null,
    state      text        not null,
    updated_at timestamptz not null default now()
);
