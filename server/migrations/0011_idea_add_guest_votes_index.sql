-- Lets MergeGuestVotes find one guest's upvotes without scanning every vote.
-- +goose Up
CREATE INDEX idea_votes_by_guest ON idea_votes (guest_id, idea_id) WHERE guest_id IS NOT NULL;

-- +goose Down
DROP INDEX idea_votes_by_guest;
