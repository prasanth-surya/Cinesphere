// Package social is the optional, public side: a username and profile
// page, following, a feed of what followed people did, reactions on
// public reviews, and the block and report controls that keep it safe.
package social

import (
	"context"
	"errors"
	"regexp"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/prasanth-surya/Cinesphere/api/internal/auth"
	"github.com/prasanth-surya/Cinesphere/api/internal/catalog"
	"github.com/prasanth-surya/Cinesphere/api/internal/tmdb"
)

var (
	ErrUsernameTaken = errors.New("that username is taken")
	ErrBadUsername   = errors.New("usernames are 3 to 20 letters, numbers or underscores")
	ErrNotFound      = errors.New("not found")
	ErrBlocked       = errors.New("blocked")
)

var usernameRe = regexp.MustCompile(`^[a-z0-9_]{3,20}$`)

// Profile is what a person can see of another, or of themselves.
type Profile struct {
	ID            int64        `json:"id"`
	Username      string       `json:"username"`
	Name          string       `json:"name"`
	Picture       string       `json:"picture"`
	Bio           string       `json:"bio"`
	Public        bool         `json:"public"`
	ShareActivity bool         `json:"share_activity"`
	Followers     int          `json:"followers"`
	Following     int          `json:"following"`
	Favourites    []tmdb.Title `json:"favourites"`
	Collections   []Collection `json:"collections"`
	Reviews       []Review     `json:"reviews"`
	Me            bool         `json:"me"`
	FollowedByMe  bool         `json:"followed_by_me"`
	BlockedByMe   bool         `json:"blocked_by_me"`
}

type Collection struct {
	ID    int64  `json:"id"`
	Name  string `json:"name"`
	Count int    `json:"count"`
	Cover string `json:"cover"`
}

// Review is a public review with its author, as the feed and profile show it.
type Review struct {
	AuthorID   int64      `json:"author_id"`
	Username   string     `json:"username"`
	AuthorName string     `json:"author_name"`
	Picture    string     `json:"picture"`
	Title      tmdb.Title `json:"title"`
	Stars      int        `json:"stars"`
	Review     string     `json:"review"`
	Spoilers   bool       `json:"spoilers"`
	RatedAt    time.Time  `json:"rated_at"`
	Likes      int        `json:"likes"`
	LikedByMe  bool       `json:"liked_by_me"`
}

// Notifier hears about the moments worth telling someone about.
type Notifier interface {
	Followed(ctx context.Context, followerID, userID int64) error
	Liked(ctx context.Context, likerID, authorID int64, kind string, tmdbID int) error
}

type Service struct {
	db      *pgxpool.Pool
	auth    *auth.Service
	catalog *catalog.Service
	notify  Notifier
}

func New(db *pgxpool.Pool, a *auth.Service, c *catalog.Service) *Service {
	return &Service{db: db, auth: a, catalog: c}
}

func (s *Service) WithNotifier(n Notifier) *Service {
	s.notify = n
	return s
}

// Me is the social side of one's own account, as settings show it.
type Me struct {
	Username      string `json:"username"`
	Bio           string `json:"bio"`
	Public        bool   `json:"public"`
	ShareActivity bool   `json:"share_activity"`
}

func (s *Service) Me(ctx context.Context, userID int64) (Me, error) {
	var m Me
	err := s.db.QueryRow(ctx, `select coalesce(username, ''), bio, public, share_activity from users where id = $1`, userID).
		Scan(&m.Username, &m.Bio, &m.Public, &m.ShareActivity)
	return m, err
}

func (s *Service) SetUsername(ctx context.Context, userID int64, username string) error {
	username = strings.ToLower(strings.TrimSpace(username))
	if !usernameRe.MatchString(username) {
		return ErrBadUsername
	}
	_, err := s.db.Exec(ctx, `update users set username = $2 where id = $1`, userID, username)
	if err != nil && strings.Contains(err.Error(), "23505") {
		return ErrUsernameTaken
	}
	return err
}

func (s *Service) SetVisibility(ctx context.Context, userID int64, public, shareActivity bool, bio string) error {
	if len(bio) > 500 {
		bio = bio[:500]
	}
	_, err := s.db.Exec(ctx, `update users set public = $2, share_activity = $3, bio = $4 where id = $1`, userID, public, shareActivity, bio)
	return err
}

func (s *Service) blocked(ctx context.Context, a, b int64) bool {
	var n int
	s.db.QueryRow(ctx, `select count(*) from blocks where (blocker_id = $1 and blocked_id = $2) or (blocker_id = $2 and blocked_id = $1)`, a, b).Scan(&n)
	return n > 0
}

// Get reads a profile by username. A private profile is only its owner's
// to see; a block in either direction hides it.
func (s *Service) Get(ctx context.Context, viewerID int64, username string) (Profile, error) {
	var p Profile
	err := s.db.QueryRow(ctx,
		`select id, coalesce(username, ''), name, picture, bio, public, share_activity from users where username = $1`, strings.ToLower(username)).
		Scan(&p.ID, &p.Username, &p.Name, &p.Picture, &p.Bio, &p.Public, &p.ShareActivity)
	if errors.Is(err, pgx.ErrNoRows) {
		return p, ErrNotFound
	}
	if err != nil {
		return p, err
	}
	p.Me = viewerID == p.ID
	if !p.Me && (!p.Public || (viewerID > 0 && s.blocked(ctx, viewerID, p.ID))) {
		return p, ErrNotFound
	}
	s.db.QueryRow(ctx, `select count(*) from follows where followed_id = $1`, p.ID).Scan(&p.Followers)
	s.db.QueryRow(ctx, `select count(*) from follows where follower_id = $1`, p.ID).Scan(&p.Following)
	if viewerID > 0 && !p.Me {
		var n int
		s.db.QueryRow(ctx, `select count(*) from follows where follower_id = $1 and followed_id = $2`, viewerID, p.ID).Scan(&n)
		p.FollowedByMe = n > 0
		s.db.QueryRow(ctx, `select count(*) from blocks where blocker_id = $1 and blocked_id = $2`, viewerID, p.ID).Scan(&n)
		p.BlockedByMe = n > 0
	}
	p.Favourites = []tmdb.Title{}
	rows, err := s.db.Query(ctx, `select kind, tmdb_id from favourites where user_id = $1 order by added_at limit 5`, p.ID)
	if err == nil {
		for rows.Next() {
			var kind string
			var id int
			if rows.Scan(&kind, &id) == nil {
				if t, err := s.catalog.Title(ctx, kind, id); err == nil {
					p.Favourites = append(p.Favourites, t)
				}
			}
		}
		rows.Close()
	}
	p.Collections = []Collection{}
	rows, err = s.db.Query(ctx,
		`select c.id, c.name, (select count(*) from collection_items i where i.collection_id = c.id),
		        coalesce((select t.poster_path from collection_items i join titles t on t.kind = i.kind and t.tmdb_id = i.tmdb_id
		                  where i.collection_id = c.id order by i.position limit 1), '')
		 from collections c where c.user_id = $1 and (c.public or $2) order by c.updated_at desc limit 20`, p.ID, p.Me)
	if err == nil {
		for rows.Next() {
			var c Collection
			if rows.Scan(&c.ID, &c.Name, &c.Count, &c.Cover) == nil {
				p.Collections = append(p.Collections, c)
			}
		}
		rows.Close()
	}
	p.Reviews, err = s.reviews(ctx, viewerID, `r.user_id = $2 and (r.public or $3)`, p.ID, p.Me)
	return p, err
}

// reviews reads public reviews with their authors; `where` may use $2 and $3.
func (s *Service) reviews(ctx context.Context, viewerID int64, where string, args ...any) ([]Review, error) {
	rows, err := s.db.Query(ctx,
		`select r.user_id, coalesce(u.username, ''), u.name, u.picture, r.kind, r.tmdb_id, r.stars, r.review, r.spoilers, r.rated_at,
		        (select count(*) from review_likes l where l.author_id = r.user_id and l.kind = r.kind and l.tmdb_id = r.tmdb_id),
		        exists (select 1 from review_likes l where l.author_id = r.user_id and l.kind = r.kind and l.tmdb_id = r.tmdb_id and l.user_id = $1)
		 from ratings r join users u on u.id = r.user_id
		 where r.review <> '' and `+where+` order by r.rated_at desc limit 30`, append([]any{viewerID}, args...)...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []Review{}
	for rows.Next() {
		var r Review
		var kind string
		var id int
		if err := rows.Scan(&r.AuthorID, &r.Username, &r.AuthorName, &r.Picture, &kind, &id, &r.Stars, &r.Review, &r.Spoilers, &r.RatedAt, &r.Likes, &r.LikedByMe); err != nil {
			return nil, err
		}
		if r.Title, err = s.catalog.Title(ctx, kind, id); err != nil {
			continue
		}
		out = append(out, r)
	}
	return out, rows.Err()
}

// TitleReviews lists public reviews of one title, the viewer's own first.
func (s *Service) TitleReviews(ctx context.Context, viewerID int64, kind string, id int) ([]Review, error) {
	rs, err := s.reviews(ctx, viewerID, `r.kind = $2 and r.tmdb_id = $3 and (r.public or r.user_id = $1) and u.public
	   and not exists (select 1 from blocks b where (b.blocker_id = $1 and b.blocked_id = r.user_id) or (b.blocker_id = r.user_id and b.blocked_id = $1))`, kind, id)
	if err != nil {
		return nil, err
	}
	for i, r := range rs {
		if r.AuthorID == viewerID && i > 0 {
			rs[0], rs[i] = rs[i], rs[0]
			break
		}
	}
	return rs, nil
}

func (s *Service) Follow(ctx context.Context, userID, targetID int64, follow bool) error {
	if userID == targetID {
		return ErrNotFound
	}
	var public bool
	if err := s.db.QueryRow(ctx, `select public from users where id = $1`, targetID).Scan(&public); err != nil || !public {
		return ErrNotFound
	}
	if s.blocked(ctx, userID, targetID) {
		return ErrBlocked
	}
	var err error
	if follow {
		var tag pgconn.CommandTag
		tag, err = s.db.Exec(ctx, `insert into follows (follower_id, followed_id) values ($1, $2) on conflict do nothing`, userID, targetID)
		if err == nil && tag.RowsAffected() > 0 && s.notify != nil {
			s.notify.Followed(ctx, userID, targetID)
		}
	} else {
		_, err = s.db.Exec(ctx, `delete from follows where follower_id = $1 and followed_id = $2`, userID, targetID)
	}
	return err
}

// Block ends the follow both ways and keeps them apart from then on.
func (s *Service) Block(ctx context.Context, userID, targetID int64, block bool) error {
	if userID == targetID {
		return ErrNotFound
	}
	if block {
		tx, err := s.db.Begin(ctx)
		if err != nil {
			return err
		}
		defer tx.Rollback(ctx)
		if _, err := tx.Exec(ctx, `insert into blocks (blocker_id, blocked_id) values ($1, $2) on conflict do nothing`, userID, targetID); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `delete from follows where (follower_id = $1 and followed_id = $2) or (follower_id = $2 and followed_id = $1)`, userID, targetID); err != nil {
			return err
		}
		return tx.Commit(ctx)
	}
	_, err := s.db.Exec(ctx, `delete from blocks where blocker_id = $1 and blocked_id = $2`, userID, targetID)
	return err
}

func (s *Service) Report(ctx context.Context, userID, aboutID int64, kind string, tmdbID int, reason string) error {
	if len(reason) > 1000 {
		reason = reason[:1000]
	}
	_, err := s.db.Exec(ctx, `insert into reports (reporter_id, about_id, kind, tmdb_id, reason) values ($1, $2, $3, $4, $5)`, userID, aboutID, kind, tmdbID, reason)
	return err
}

func (s *Service) LikeReview(ctx context.Context, userID, authorID int64, kind string, tmdbID int, like bool) error {
	var err error
	if like {
		var tag pgconn.CommandTag
		tag, err = s.db.Exec(ctx, `insert into review_likes (user_id, author_id, kind, tmdb_id) values ($1, $2, $3, $4) on conflict do nothing`, userID, authorID, kind, tmdbID)
		if err == nil && tag.RowsAffected() > 0 && s.notify != nil && userID != authorID {
			s.notify.Liked(ctx, userID, authorID, kind, tmdbID)
		}
	} else {
		_, err = s.db.Exec(ctx, `delete from review_likes where user_id = $1 and author_id = $2 and kind = $3 and tmdb_id = $4`, userID, authorID, kind, tmdbID)
	}
	return err
}

// Person is a row in a followers or following list, or a search hit.
type Person struct {
	ID       int64  `json:"id"`
	Username string `json:"username"`
	Name     string `json:"name"`
	Picture  string `json:"picture"`
}

func (s *Service) People(ctx context.Context, viewerID int64, query string, where string, args ...any) ([]Person, error) {
	rows, err := s.db.Query(ctx,
		`select u.id, coalesce(u.username, ''), u.name, u.picture from users u
		 where u.public and u.username is not null and `+where+`
		   and not exists (select 1 from blocks b where (b.blocker_id = $1 and b.blocked_id = u.id) or (b.blocker_id = u.id and b.blocked_id = $1))
		 order by u.name limit 50`, append([]any{viewerID}, args...)...)
	if err != nil {
		return nil, err
	}
	people, err := pgx.CollectRows(rows, pgx.RowToStructByPos[Person])
	if people == nil {
		people = []Person{}
	}
	return people, err
}

// FeedItem is one thing a followed person did.
type FeedItem struct {
	Kind       string      `json:"kind"` // watched, reviewed, collection
	At         time.Time   `json:"at"`
	Person     Person      `json:"person"`
	Title      *tmdb.Title `json:"title,omitempty"`
	Stars      int         `json:"stars,omitempty"`
	Review     string      `json:"review,omitempty"`
	Spoilers   bool        `json:"spoilers,omitempty"`
	Collection *Collection `json:"collection,omitempty"`
}

// Feed is what the people someone follows have done lately: watches (when
// shared), public reviews, and new public collections.
func (s *Service) Feed(ctx context.Context, userID int64) ([]FeedItem, error) {
	rows, err := s.db.Query(ctx,
		`select 'watched', d.watched_on::timestamptz, u.id, coalesce(u.username,''), u.name, u.picture, d.kind, d.tmdb_id, 0, '', false, 0, ''
		 from diary d join users u on u.id = d.user_id join follows f on f.followed_id = u.id
		 where f.follower_id = $1 and u.public and u.share_activity
		 union all
		 select 'reviewed', r.rated_at, u.id, coalesce(u.username,''), u.name, u.picture, r.kind, r.tmdb_id, r.stars, r.review, r.spoilers, 0, ''
		 from ratings r join users u on u.id = r.user_id join follows f on f.followed_id = u.id
		 where f.follower_id = $1 and u.public and r.public and r.review <> ''
		 union all
		 select 'collection', c.updated_at, u.id, coalesce(u.username,''), u.name, u.picture, '', 0, 0, '', false, c.id, c.name
		 from collections c join users u on u.id = c.user_id join follows f on f.followed_id = u.id
		 where f.follower_id = $1 and u.public and c.public
		 order by 2 desc limit 60`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []FeedItem{}
	for rows.Next() {
		var it FeedItem
		var kind string
		var tmdbID int
		var cid int64
		var cname string
		if err := rows.Scan(&it.Kind, &it.At, &it.Person.ID, &it.Person.Username, &it.Person.Name, &it.Person.Picture, &kind, &tmdbID, &it.Stars, &it.Review, &it.Spoilers, &cid, &cname); err != nil {
			return nil, err
		}
		if tmdbID > 0 {
			t, err := s.catalog.Title(ctx, kind, tmdbID)
			if err != nil {
				continue
			}
			it.Title = &t
		}
		if cid > 0 {
			it.Collection = &Collection{ID: cid, Name: cname}
		}
		out = append(out, it)
	}
	return out, rows.Err()
}
