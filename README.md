# Ripped

Ripped is an AI-powered fitness app that helps you focus on training while simplifying nutrition tracking, workout planning, and weight progression.

## Features

- **Food photo analysis** — estimate calories from a photo of your meal and manually adjust the results.
- **AI-assisted workout planning** — create a workout plan and discuss adjustments with your AI assistant.
- **Training goals** — set fitness goals for a specific time frame.
- **Activity tracking** — visualize your workout and nutrition history with an activity chart.
- **Personalized AI chat** — discuss training, nutrition, and everyday questions with an assistant that has access to your profile.
- **On-the-fly workout adjustments** — adapt your session when you have less time or equipment is unavailable.
- **“Same as yesterday”** — reuse the previous day’s nutrition entries to save time.

## Tech Stack

- **Frontend:** Next.js, TypeScript
- **Backend:** Go, microservices
- **AI:** Google Gemini
- **Database:** PostgreSQL
- **Cache:** Redis

## Services

| Service | Responsibilities |
| --- | --- |
| Users | Authentication, user management, and profiles |
| AI | AI interactions, food photo analysis, and chat |
| Workouts | Workout plans, training logs, and goals |
| Nutrition | Food entries, calorie tracking, and nutrition history |
| Frontend | Web interface built with Next.js and TypeScript |

## External Dependencies

- **Redis**
- **Google Gemini API**
- **PostgreSQL**