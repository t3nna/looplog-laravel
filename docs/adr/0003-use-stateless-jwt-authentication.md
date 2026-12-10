# Use stateless JWT authentication

Looplog authenticates protected requests by verifying a signed JWT through a Laravel Go request guard. SQLite stores the private account and its password hash, and the token carries the account identity without a server-side session. This keeps stateless authentication part of the learning project while retaining Laravel’s password hashing and authorization conventions.
