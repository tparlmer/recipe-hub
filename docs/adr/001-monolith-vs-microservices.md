# Architecture Decision Reference 001
## Monolith vs Microservices

I chose to use an elegant monolith vs microservices because of the ease of deployment for a single binary. This app is written in Golang, and will use server-side rendering for the frontend via an htmx-powered hypermedia API. This means that the ENTIRE APPLICATION can be deployed as a single compiled binary file.

This decision reflects our goal of ANTI-FRAGILE ARCHITECTURE. We always balance our desire for features, with the downsides of fragility. An example of unecessary fragility is the common SPA (Single Page Application). The division between a client codebase and a server codebase that communicate with a json API creates a much larger surface area for failure. This is reflected in debugging between two codebases, complexity in deployment, the pressure to use languages such as Typescript which require multiple compilation steps, have too many dependencies, etc...

For a similar reason we are choosing NOT to use microservices, as this approach also broadens our surface area of potential failures.

The elegant monolith is the best approach. We want Recipe Hub to be the most feature rich recipe app on the internet. Each feature will be contained in its own service (according to the Go-Kit philosophy). These features will be toggled on an off allowing for modularity of development while keeping the diverse features functioning in the monolith codebase.