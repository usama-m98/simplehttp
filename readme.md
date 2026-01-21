Simple http is a simple http server that returns http handlers as errors and has canonical logs (wide events)


Inspired by:
- Anthonygg (Youtube) - for the error handling
- httplog (go-chi) - for the logging package

# Reasoning
Watched a video on the implementation and thought that the idea of canonical logs are great for building an app.
Therefore, I decided to build it out myself based on the video I watched and how httplog implements logging and the way it uses ctx to store the log attributes. I didn't need something as detailed as httplog, so I wrote it myself.
