# YouTube notifications

Sends custom notifications of my favourite shows.

## Setup

1. Create the table in MariaDB with `schema.sql`.
2. Copy `.env.example` to `.env` and fill in the values. `.env` is gitignored. `YOUTUBE_NOTIFICATIONS_SEARCHES` says which
   channels to watch and which words the title must have.
3. Run `./run.sh` (from cron, hourly). `./db-clean.sh` deletes videos older than 30 days.

## License

MIT. See `LICENSE`.
