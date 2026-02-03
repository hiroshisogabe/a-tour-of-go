# A Tour of Go

## Why this repo?

When starting my journey in the `Go` world, I went to the official website and got attracted by the [Tour of Go](https://go.dev/tour/list) section on the [Get Started](https://go.dev/learn/) page.

I tried the online version and could achieve some of the exercises, which I decided to create a repo and show the possible solutions I implemented. It was a bit of back and forth because usually the previous page shows what you need to complete the exercise, nevertheless I did not complete all of them.

## Was AI used?

To complete the exercises I did not use any AI. It might be the reason I did not come up with the best solution or could not propose any solution, especially when the topic wasn't easy in addition to the problem described to be solved with the learned topic, e.g. channels and the equivalent binary tree [exercise](https://go.dev/tour/concurrency/8).

However when bringing the exercises I could complete to this repo, I faced an early issue: how do I start a `go` repo? At this moment I realized I should have started from the [Documentation](https://go.dev/doc/) section and not the [Tour of Go](https://go.dev/tour/list). I then asked Gemini that suggested me how to do it in some steps, thus from this point on I started to use AI.

## Was it just copy and paste the exercises?

Some dependencies were imported and worked "magically" in the Go Playground for some of the exercises, nevertheless when trying to run them locally I noticed something fair: I'd need to install the missing dependencies.

Gemini told me I could use `go get <dependency>` to install the missing dependency. So I ran the command and it changed the `go.mod` with the addition of the new library and a new file appeared: the `go.sum`. After that, the exercise ran as it did in the Go Playground.

## Tech notes

As you might know, to run the exercises you need to have `go` installed in your enviroment. You can check the [Download and install](https://go.dev/doc/install) page from the official website.

The exercises are split into folders which has only one `go` file inside, therefore once in the root path of the project, it can be run with:

```bash
go run ./<exercise_folder>
```

And the available exercises are in the following folders:

```plaintext
.
├── errors/
├── fibonacci_closure/
├── loops_and_functions/
├── maps/
└── stringers/
```

## Is this the end?

Asking AI to find the solution after investing a few minutes, half an hour, or even a whole hour is tempting, I cannot deny.

Nevertheless I really want to create a better understanding throught the documentation, I'd say in the harder way, thus be able to solve some of the other exercises, for instance the interesting [rot13Reader](https://go.dev/tour/methods/23).
