# CineSphere — Product Feature Overview

**Positioning:** A personal movie and television discovery, tracking, and
social platform.

**Tagline:** Discover. Track. Remember. Share.

CineSphere helps people discover movies and TV shows that match their
taste, organise what they want to watch, record what they have watched,
understand their entertainment preferences, and optionally share their
movie experiences with others.

This document describes the product and user-facing features only.

------------------------------------------------------------------------

## 1. Product vision

CineSphere should become a central place for a person's movie and
TV-show experience. Users should be able to:

- Discover movies and shows they are likely to enjoy.
- Find hidden gems beyond mainstream recommendations.
- Maintain a personal watchlist.
- Track movies and shows they have watched.
- Record ratings, reviews, and personal notes.
- Organise titles into custom collections.
- Understand their viewing habits and entertainment taste.
- Discover recommendations from other movie lovers.
- Track progress through TV-show seasons and episodes.
- Find where a title is available to watch, where supported.

The experience should feel like a personalised entertainment
destination, not merely a movie database.

## 2. Accounts, profiles, and onboarding

### 2.1 Account creation

- Sign in using Google (name, email address, profile image).
- One personal profile per account.
- Editable display name, username, profile picture, and bio.
- Sign-out and account deletion.

### 2.2 Guided onboarding

About 3–5 minutes, saves progress, optional questions can be skipped,
everything editable later.

- **A. Genre preferences** — multiple genres: Action, Adventure,
  Animation, Comedy, Crime, Documentary, Drama, Fantasy, Horror,
  Mystery, Romance, Science fiction, Thriller, War, Western, Family,
  History, Music.
- **B. Language preferences** — multiple languages, for example English,
  Telugu, Hindi, Tamil, Malayalam, Kannada, Korean, Japanese, Spanish,
  French, Mandarin.
- **C. Favourite movies and shows** — pick about 3–5 titles by search;
  initial taste signals; skippable.
- **D. Storytelling preferences** — mind-bending, unexpected twists,
  slow-burn, emotional, complex characters, realistic, dark themes,
  nonlinear, strong world-building, visually impressive,
  character-driven, fast-paced.
- **E. Viewing preferences** — movies, TV shows, or both; short, medium
  or long runtime; classic or modern; popular or hidden gems; original
  audio or dubbed; subtitles; completed or currently running shows.
- **F. Content exclusions** — genres or themes to avoid; optional and
  editable.
- **G. Summary** — review and change before finishing; personalises the
  initial home screen.

## 3. Home dashboard

Personalised, helps users decide quickly. Sections:

1. Made for You
2. Continue Watching
3. Because You Loved...
4. Hidden Gems
5. Trending Now
6. Popular This Week
7. New Releases
8. Upcoming Releases
9. Your Watchlist
10. Recently Watched
11. Recommended by People You Follow
12. Random Discovery

The most personally relevant sections appear first; the page should not
overwhelm.

## 4. Discovery

### 4.1 Categories

Trending, popular, top rated, upcoming, new releases, hidden gems,
critically acclaimed, underrated, award-winning, cult classics,
international cinema, regional cinema, by decade, by director, by actor,
by genre (movies and TV).

### 4.2 Combinable filters

| Filter          | Options                                      |
| --------------- | -------------------------------------------- |
| Genre           | One or multiple                              |
| Language        | One or multiple                              |
| Release year    | Year or range                                |
| Rating          | Minimum rating                               |
| Runtime         | Short, medium, long, or custom               |
| Popularity      | Popular to lesser-known                      |
| Content type    | Movie or TV show                             |
| Release/status  | Upcoming, released, ongoing, ended           |
| Mood/story      | Emotional, suspenseful, mind-bending, more   |
| Original/dubbed | Original audio or dubbed availability        |

### 4.3 Special experiences

Surprise Me, Hidden Gems Finder, Similar to This, Movie Roulette (from
the watchlist), Explore by Mood, Explore by Decade, Explore by Language.

## 5. Personalised recommendations

### 5.1 Signals

Onboarding preferences, favourite titles, genres, languages, ratings,
watched titles, watchlist activity, repeated viewing, favourite directors
and actors, storytelling styles, recommendation feedback, exclusions.

### 5.2 Categories

Made for You; Because You Liked This; Hidden Gems for You; Outside Your
Comfort Zone; Highly Rated but Overlooked; Your Next Favourite.

### 5.3 Feedback

Like, dislike, not interested, save to watchlist, already watched, hide.
Recommendations learn from this over time.

### 5.4 Transparency

Every recommendation says why: "because you enjoy mystery thrillers",
"similar storytelling to one of your favourites", "highly rated within
your preferred language", and so on. Avoid repeating the same kind of
title; variety matters.

## 6. Title detail pages

**Shared:** poster and backdrop, title and original title, release date
or period, genres, language, synopsis, runtime or episode information,
age rating where available, popularity and community rating, trailer,
cast and crew, production companies, similar titles, where to watch.

**Movies:** runtime, release date, director, writers, main cast,
production details, related movies, user ratings and reviews.

**TV shows:** first and latest release dates, status (ongoing, ended,
cancelled), seasons and episode counts, season-wise information, episode
list with descriptions, cast and crew, similar shows.

**Actions:** add to watchlist, mark as watched, rate, review, personal
notes, add to a collection, share, favourite, not interested, similar
recommendations.

## 7. Watchlist

Add and remove titles, mark watched, search and filter, sort by date
added, release date, rating, popularity or title, separate movies and
shows, personal priority, optional notes, upcoming versus released,
reminders for selected upcoming releases.

A watchlist is not viewing history: saving means wanting to watch.

## 8. Diary and viewing history

Mark watched with a date, rating, review, private notes; record
rewatches (several entries, one current overall rating); chronological
timeline; filter by year, month, genre, language, type; recently
watched.

**TV progress:** mark episodes watched; current season and episode;
watched and remaining; continue from the last episode; complete a
season; mark a show completed, paused or dropped; start and finish
dates.

## 9. Ratings, reviews, and notes

- Ratings on one consistent scale, editable, shown apart from community
  ratings.
- Reviews: longer text, public or private, spoiler warnings, others'
  public reviews, reactions if enabled.
- Private notes: why they liked it, favourite scene, memorable moment,
  who they watched with, whether they'd recommend it.

## 10. Collections

User-made lists such as "Best Telugu thrillers" or "Movies worth
rewatching": create, edit, delete; add, remove and reorder titles;
description and cover image; private or public; share; follow or save
others' collections when social is enabled.

## 11. Taste intelligence and statistics

**Taste profile:** favourite genres, languages, directors, actors,
decades, average rating, preferred runtime, most watched genres and
languages, storytelling styles.

**Statistics:** totals of movies, shows, episodes and viewing time; this
year and this month; average rating; highest rated; most watched;
rewatches; activity over time.

**Yearly recap** and **taste evolution** over time.

## 12. Social (optional)

Private by default. Public profile with name, username, picture, bio,
favourites, public lists and reviews, optional stats, followers.
Follow and unfollow; discover similar taste; a feed of followed users'
activity; reactions, comments if enabled, sharing, recommending a title
to someone; block and report; full privacy controls over profile,
collections, reviews, activity and followers.

## 13. Notifications

Personal activity (continue a show, watchlist reminders, followed
collections, interactions), content updates (upcoming releases, new
seasons, matching new titles, availability), social (new follower,
reactions, shared recommendations). Each category can be switched off;
push, email or in-app where supported; frequency and quiet hours; no
duplicates.

## 14. Search

Movies, TV shows, actors, directors, writers, genres, languages, users,
public collections. Suggestions while typing, recent and popular
searches, filters, title or original title, cast or crew, clear history.

## 15. Where to watch

Streaming, rent and buy options by country with links and a
last-updated note; availability changes, so say so.

## 16. Settings

Profile (name, username, picture, bio, visibility), preferences (every
onboarding answer, recommendation preferences), privacy (profile,
collections, reviews, activity, followers, blocked users), account
(Google sign-in, notifications, data export, deletion, sign out).

## 17. Quality, safety, and trust

Personal versus community ratings, official versus user content,
spoilers marked, reporting and blocking, moderation of public content,
honest recommendation claims, privacy respected, clear export and
deletion, last-updated on time-sensitive data.

## 18. Visual identity

A premium cinematic dark experience: deep charcoal and near-black
backgrounds, one violet accent in a few shades (solid for actions and
selection, a light tint for highlights and ratings, a dark tint for
surfaces),
strong poster and backdrop imagery, clean typography, spacious layouts,
elegant cards and carousels, subtle motion, consistent icons, responsive
desktop and mobile.

Primary navigation: Home, Discover, Watchlist, Diary, Collections, Taste
Profile, Social, Profile and Settings. Simplified on mobile.

------------------------------------------------------------------------

## 19. Release priorities

**MVP:** sign-in and profile, guided onboarding, home dashboard,
discovery, search and filters, detail pages, recommendations from
initial preferences, watchlist, watched history, ratings, basic reviews
and notes, collections, basic TV progress, basic statistics,
private-by-default profile, in-app notifications.

**Version 1:** smarter recommendations, Hidden Gems Finder, mood
discovery, advanced filters and statistics, yearly recap, taste
evolution, rewatch tracking, better episode tracking, streaming
availability, push notification preferences, detailed taste profile.

**Version 1.5:** public profiles, follow and unfollow, social feed,
public reviews and collections, reactions and comments, sharing,
blocking and reporting, social privacy controls.

**Version 2:** recommendations from similar users, deeper taste
intelligence, collaborative collections and shared watchlists,
friend-based recommendations, watch-together planning, discovery
challenges and themed lists, richer insights, seasonal recaps.

## 20. Principles

1. Personalisation first.
2. Private by default.
3. Movies and TV shows matter equally.
4. Discovery over popularity alone.
5. Transparent recommendations.
6. User control over preferences and data.
7. A meaningful personal history.
8. No unnecessary complexity.
9. Quality over quantity.
10. A distinctive identity: a premium movie companion, not a generic
    database.

## 21. Summary

| Experience         | Purpose                                     |
| ------------------ | ------------------------------------------- |
| Home               | A personalised entertainment dashboard      |
| Discover           | Find movies and TV shows                    |
| Watchlist          | Save what to watch later                    |
| Diary              | Record what has been watched                |
| Collections        | Organise favourite titles                   |
| Taste Intelligence | Understand preferences and viewing habits   |
| Social             | Discover and share through other movie lovers |

_It doesn't just help you find something to watch. It understands what
you love, remembers what you've watched, helps you discover what you
might love next, and gives you a place to keep your entire movie
journey._
