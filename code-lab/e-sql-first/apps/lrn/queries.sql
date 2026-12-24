-- name: CardsSince :many
select * from lrn.cards
where rev > $1
order by rev;

-- A card that is already there stays as it is.
-- name: AddCard :exec
insert into lrn.cards (id, sub_id, kind, body, state)
values ($1, $2, $3, $4, 'inbox')
on conflict (id) do nothing;
