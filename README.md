# OpenSlides Projector Service

## Environment variables

All configuration is done via environment variables. Every variable is optional and has a default value, so the service can be started without any configuration in a development setup.

| Variable                        | Default                                              | Description                                                                                                                                              |
| ------------------------------- | ---------------------------------------------------- | -------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `BIND`                          | `:9051`                                              | Address and port the HTTP server listens on.                                                                                                             |
| `OPENSLIDES_DEVELOPMENT`        | `false`                                              | Enable development mode. Pretty prints logs and falls back to the password `openslides` if the Postgres password secret file can not be read.            |
| `OPENSLIDES_PUBLIC_ACCESS_ONLY` | `false`                                              | Only use publicly accessible data. Live vote data from the vote service is not loaded.                                                                   |
| `OPENSLIDES_LOG_LEVEL`          | `info` (production), `trace` (development)           | Log level. One of `trace`, `debug`, `info`, `warn`, `error`, `fatal`, `panic`.                                                                           |
| `METRIC_INTERVAL`               | `5m`                                                 | Interval in which projector metrics are collected. Go duration format (e.g. `5m`, `30s`).                                                                |
| `RESTRICTER_URL`                | `http://autoupdate:9012/internal/autoupdate`         | URL of the resticter service used to check restricted (protected) collections.                                                                           |
| `DATABASE_HOST`                 | `localhost`                                          | Postgres host.                                                                                                                                           |
| `DATABASE_PORT`                 | `5432`                                               | Postgres port.                                                                                                                                           |
| `DATABASE_NAME`                 | `openslides`                                         | Postgres database name.                                                                                                                                  |
| `DATABASE_USER`                 | `openslides`                                         | Postgres user.                                                                                                                                           |
| `DATABASE_PASSWORD_FILE`        | `/run/secrets/postgres_password`                     | Path to a file containing the Postgres password.                                                                                                         |
| `MESSAGE_BUS_HOST`              | `localhost`                                          | Host of the Redis message bus server.                                                                                                                    |
| `MESSAGE_BUS_PORT`              | `6379`                                               | Port of the Redis message bus server.                                                                                                                    |

## Metrics

The service logs metrics as a JSON blob in the `metric` field of a log message.
The interval is configured with `METRIC_INTERVAL` (default `5m`).

Example log line:

```json
{"time":"2026-01-15T12:30:19.999Z","level":"info","metric":{"projectors":2,"renderedProjections":3,"subscribers":4,"dbListeners":1}}
```

The following metrics are logged:

| Metric                | Description                                                                             |
| --------------------- | --------------------------------------------------------------------------------------- |
| `projectors`          | Number of projectors managed by the projector pool.                                     |
| `renderedProjections` | Total number of rendered projections across all projectors.                             |
| `subscribers`         | Number of active subscribers (SSE connections) listening for projector content updates. |
| `dbListeners`         | Number of active datastore change listeners registered on the database.                 |

## Slides

To create new slides certain steps need to be done. 
This section will give a brief overview on how slides are structured in the projector service.

The following files are relevant for a slide of type `slide_name`:

```
pkg/
├─ projector/
│  ├─ slide/
│  │  ├─ <slide_name>.go
│  │  ├─ slide.go
templates/
├─ slides/
│  ├─ <slide_name>.html
web/
├─ src/
│  ├─ slide/
│  │  ├─ <slide_name>.css
│  │  ├─ <slide_name>.js
│  ├─ projector.js

```

### Slide handler

The projector decides on which slide to display by the field `type` of a projection.

A projection type needs to be registered in `slide.go` in the function `New` to be handled by the projector service. 
Projections not registered there will be ignored. 

```go
	routes["projection_type"] = ProjectionTypeSlideHandler
```

Projection handlers are functions that provide the data needed for a projection. 
Handlers should be created in an individual file per projection type in `pkg/projector/slide/<projection_type>.go`.

A handler receives a `projectionRequest` struct which contains the projection and other relevant data to create the projection. 
The return value of the handler is a `map[string]any` which contains the data that will be passed to the template. 
When returning a `nil` map the slide will not be rendered. 
The function signature of a handler needs to be as following: 

```go
func ProjectionTypeSlideHandler(ctx context.Context, req *projectionRequest) (map[string]any, error)
```

### Template

After a handler is executed the provided data will be automatically passed to the template in `templates/slides/<projection_type>.html`.
A custom template can be used by passing a `_template` field in the map returned by the handler.
In that case `templates/slides/<_template>.html` is used. 

The templates are parsed with Go `html/template` library.

### (optional) Add stylesheets and scripts

Stylesheets and JavaScript can be added in `web/src/slide/`.

When adding stylesheets the filename should contain the projection type. 
The created stylesheet should be added in the projection template at the top as following:

```html
<link rel="stylesheet" type="text/css" href="/system/projector/static/slide/<projection_type>.css" />
```

The preferred way of adding JavaScript to a slide is by creating a custom html element. 
For this web components should be used. 
A guide for this can be found [here](https://developer.mozilla.org/de/docs/Web/API/Web_components/Using_custom_elements).
The web component needs to be registered in `web/src/projector.js`.

After changing stylesheets or JavaScript they need to be bundled.
The make targets `build-web-assets` and `build-watch-web-assets` can be used for this.
