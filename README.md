# CodeQuest

Platform belajar programming interaktif berbahasa Indonesia.

## Status
Early development. Official Laravel Go scaffold is not installed yet. The standalone quiz grading package is the first tested domain component.

## Stack
Official Laravel Go, Inertia, React, TypeScript, Tailwind, PostgreSQL.

## Setup
Follow https://laravel.com/go and generate the official scaffold in a separate directory, then merge it carefully into this repository. Preserve internal/quiz and existing project documentation. Never commit .env or credentials.

## Test standalone domain package
```sh
GO111MODULE=off go test ./internal/quiz
```

## MVP
Courses, modules, lessons, reusable question engine, server-side grading, progress, XP and admin management. Initial content: JavaScript, SQL, Regex. Arbitrary code execution is deferred until isolated workers are available.
