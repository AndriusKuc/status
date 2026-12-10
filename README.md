# HTTP Kafana

**A Balkan dish for every HTTP status code.**

<p align="center">
  <a href="docs/posters/411.jpg"><img src="docs/posters/411.jpg" width="32%" alt="411 Length Required, pictured as a plate of ćevapi"></a>
  <a href="docs/posters/404.jpg"><img src="docs/posters/404.jpg" width="32%" alt="404 Not Found, pictured as an empty plate"></a>
  <a href="docs/posters/451.jpg"><img src="docs/posters/451.jpg" width="32%" alt="451 Unavailable For Legal Reasons, pictured as a flask of home-made rakija"></a>
</p>

HTTP Kafana is a small web service, written in Go, that answers every HTTP
status code with a poster of Balkan food. `411 Length Required` is a plate of
ćevapi ("five or ten?"), `404 Not Found` is an empty plate, and
`451 Unavailable For Legal Reasons` is a flask of home-made rakija.

There are 62 status codes on the menu. Each one has a poster, a web page and a
JSON document, so you can drop it into an error page, a chat message or an API
client.

A *kafana* is the traditional Balkan tavern: checked tablecloths, a grill that
never goes out, and a waiter who answers most requests with a single word.
That makes it a natural home for status codes. The project is a Balkan cousin
of [http.pizza](https://http.pizza/) and [http.cat](https://http.cat/).

![The HTTP Kafana home page: a menu card on a red checked tablecloth, with the 1xx posters below](docs/home.jpg)

## Contents

- [Endpoints](#endpoints)
- [What is on the menu](#what-is-on-the-menu)
- [Run it](#run-it)
- [Publish it as a static site](#publish-it-as-a-static-site)
- [How it is built](#how-it-is-built)
- [Add a dish](#add-a-dish)
- [Credits and licences](#credits-and-licences)

## Endpoints

Put a three digit status code in the address. Everything is a `GET`.

| Request | Response |
| --- | --- |
| `/{code}.jpg` | The poster as a 1000 × 875 JPEG |
| `/small/{code}.jpg` | The same poster at 400 × 350, for grids and thumbnails |
| `/{code}.json` | The dish as JSON: title, dish, note, links and photo credit |
| `/{code}` | A web page about the dish |
| `/menu.json` | Every dish on the menu as one JSON array |
| `/` | The whole menu as a gallery |
| `/healthz` | `ok`, for load balancers and uptime checks |

Use a poster anywhere an image goes:

```html
<img src="https://your-kafana.example/404.jpg" alt="404 Not Found">
```

Every code also has a page with the dish, the waiter's note, copyable links
and the photo credit:

![The page for 411 Length Required](docs/dish.jpg)

Or ask for the data:

```console
$ curl https://your-kafana.example/418.json
```

```json
{
  "status_code": 418,
  "title": "I'm a teapot",
  "class": "Client error",
  "dish": {
    "name": "Džezva",
    "about": "The long-handled copper pot in which Bosnian coffee is brewed and brought to the table."
  },
  "note": "This is a džezva. It makes coffee, and it will not be talked into brewing tea.",
  "url": "https://your-kafana.example/418",
  "image": {
    "jpg": "https://your-kafana.example/418.jpg",
    "small": "https://your-kafana.example/small/418.jpg"
  },
  "photo": {
    "author": "İhsan Işık",
    "license": "CC BY 3.0",
    "license_url": "https://creativecommons.org/licenses/by/3.0",
    "source": "https://commons.wikimedia.org/wiki/File:Bosnian_Coffee_D%C5%BEezva_2_(118608691).jpeg"
  }
}
```

A few things worth knowing:

- **Unknown codes get the 404 dish.** `/999.jpg` answers `404` with the 404
  poster, `/999.json` with the 404 document and `/999` with the 404 page, so
  the response always has the shape the client asked for.
- **Posters cache well.** They carry an `ETag` and `Cache-Control: public,
  max-age=86400`, and support conditional and range requests.
- **Any site may embed them.** Every response is sent with
  `Access-Control-Allow-Origin: *`.
- **Reads only.** `GET` and `HEAD` are served; other methods get `405`.

## What is on the menu

The 61 status codes with an assigned meaning in the
[IANA registry](https://www.iana.org/assignments/http-status-codes), plus
`418`. A taste:

| Code | Status | Dish | The waiter's note |
| --- | --- | --- | --- |
| 100 | Continue | Slatko | You have been received. Take one spoonful, drink the water, and carry on with the visit. |
| 200 | OK | Burek | Warm burek and a cup of yoghurt. The request has succeeded and no further questions are needed. |
| 206 | Partial Content | Gibanica | You asked for a piece, not the tray. Send another range request when you are ready for more. |
| 303 | See Other | Sirnica | In Sarajevo there is no such thing as burek with cheese. Burek is meat. What you want is listed under another name: see sirnica. |
| 304 | Not Modified | Zimnica | Nothing has changed since you last looked. Serve from the cache in the pantry. |
| 404 | Not Found | Prazan tanjir | „Nema.” It is on the menu, it was here this morning, and there is none. |
| 405 | Method Not Allowed | Luk | `DELETE /luk` is not allowed on this resource. The onion comes with the ćevapi. |
| 411 | Length Required | Ćevapi | Five or ten? The order cannot be processed until you state the length. |
| 415 | Unsupported Media Type | Piletina | “Do you have anything vegetarian?” “We have chicken.” |
| 418 | I'm a teapot | Džezva | This is a džezva. It makes coffee, and it will not be talked into brewing tea. |
| 451 | Unavailable For Legal Reasons | Domaća rakija | Officially this bottle does not exist. Unofficially your host's uncle made it, and it is the best you will ever taste. |
| 503 | Service Unavailable | Pečenje | Sunday lunch has just ended and the whole household is asleep. Retry after two hours. |
| 508 | Loop Detected | Motana pita | Start at the edge and follow it round. You will be full long before you find the end. |

The status classes are the waiter's five standard answers:

| Class | Meaning | The waiter says |
| --- | --- | --- |
| 1xx | Informational | „Samo momenat.” Just a moment. |
| 2xx | Success | „Izvolite.” Here you are. |
| 3xx | Redirection | „Nije ovde, tamo preko.” Not here, over there. |
| 4xx | Client error | „Ne može.” Can't be done. |
| 5xx | Server error | „Kuhinja ne radi.” The kitchen is closed. |

The full menu lives in [`assets/menu.json`](assets/menu.json).

## Run it

You need Go 1.26 or newer. Nothing else: the photos, fonts and templates are
compiled into the binary.

```console
$ go run ./cmd/kafana
time=… level=INFO msg="kafana is open" addr=:8080 dishes=62
```

Then open <http://localhost:8080>.

With Docker:

```console
$ docker build -t http-kafana .
$ docker run --rm -p 8080:8080 http-kafana
```

### Configuration

| Flag | Environment | Default | Purpose |
| --- | --- | --- | --- |
| `-addr` | `PORT` (port only) | `:8080` | Address to listen on |
| `-base-url` | `BASE_URL` | taken from each request | Public address used in links, for example `https://kafana.example` |

Set the base URL when the service sits behind a proxy or under a path prefix.
Without it, links are built from the request's `Host` header and
`X-Forwarded-Proto`.

### Commands

```console
$ kafana serve    # run the web service (the default)
$ kafana export   # write the whole site to ./dist as static files
$ kafana credits  # print photo credits as Markdown
```

## Publish it as a static site

Nothing on the site changes between requests, so it can also be served
without the Go process. `export` paints every poster and writes every page:

```console
$ go run ./cmd/kafana export -out dist -base-url https://example.github.io/status
wrote 62 dishes to dist
```

```
dist/
├── index.html
├── menu.json
├── 404.html  404.json  404.jpg     one set per status code
├── small/404.jpg
└── static/
```

The output works on any static host that serves `404.html` for `/404`, which
includes GitHub Pages and Cloudflare Pages. Both also use `404.html` as their
not-found page, so unknown addresses still land on the empty plate.

**GitHub Pages.** The workflow in
[`.github/workflows/pages.yml`](.github/workflows/pages.yml) exports and
deploys the site on every push to `main`. Turn it on once under *Settings →
Pages → Build and deployment → Source: GitHub Actions*.

**Cloudflare Pages.** Connect the repository and set:

| Setting | Value |
| --- | --- |
| Build command | `go run ./cmd/kafana export -out dist -base-url https://your-project.pages.dev` |
| Build output directory | `dist` |
| Environment variable | `GO_VERSION` = `1.26.0` |

Use your own domain as the base URL if you attach one.

The static site has no `/healthz`, and unknown `.jpg` and `.json` addresses
get the host's HTML not-found page instead of the 404 dish in a matching
format. Everything else behaves the same.

## How it is built

```
cmd/kafana/        command line: serve, export, credits
internal/menu/     the domain: status codes, dishes, courses, validation
internal/poster/   paints a photo and a caption into a poster
internal/site/     pages, JSON documents and cached posters, written to io.Writer
internal/server/   net/http adapter: routing, caching headers, logging
internal/export/   file system adapter: the static site
assets/            menu.json, photos, fonts, templates and CSS, embedded
```

The dependency arrows point inwards. `menu` and `poster` know nothing about
each other or about the web. `site` combines them and writes to plain
`io.Writer`s. `server` and `export` are two thin adapters over `site`: one
speaks HTTP, the other writes files, and neither contains any rendering
logic. Swapping the router, or adding a third adapter, touches one package.

There is no web framework. Routing uses the standard library's
`http.ServeMux`, and the only dependency outside the standard library is
[`golang.org/x/image`](https://pkg.go.dev/golang.org/x/image) for font
rendering and image scaling.

Posters are not stored in the repository. Each one is painted on first
request from a 960 × 640 photo, the status code and two fonts, then kept in
memory.

## Add a dish

1. Put a landscape JPEG in `assets/photos/{code}.jpg`. Around 960 × 640 is
   plenty; the poster crops to 3:2 from the centre.
2. Add an entry to [`assets/menu.json`](assets/menu.json) with the title,
   the dish, a one-line note and the photo credit.
3. Run `make credits test`.

The tests refuse a menu entry without a photo, a credit or a note.

```console
$ make test     # go test ./...
$ make lint     # go vet and gofmt
$ make run      # serve on :8080
```

## Credits and licences

- **Photographs** come from [Wikimedia Commons](https://commons.wikimedia.org/)
  and keep their own licences, mostly Creative Commons Attribution-ShareAlike.
  [CREDITS.md](CREDITS.md) lists the photographer, licence and source of each
  one, and so does every dish page and JSON document. A poster is a derivative
  of its photo and is shared under the same licence.
- **Fonts** are [Anton](https://fonts.google.com/specimen/Anton) and
  [Courier Prime](https://fonts.google.com/specimen/Courier+Prime), both under
  the SIL Open Font License 1.1. The licence texts are in
  [`assets/static/fonts`](assets/static/fonts).
- **The idea** belongs to [http.cat](https://http.cat/),
  [http.pizza](https://http.pizza/) and the long line of status code
  galleries before them.

Prijatno!
