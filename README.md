# hans-go

Go client for the public API of [HANS](https://volcanoes.usgs.gov/hans-public/api/), the USGS Hazard Notification System for volcanoes: alert levels, facts about the US volcanoes and the notices of their observatories. Go 1.27+, standard library only.

    go get github.com/wazazaby/hans-go

```go
client := hans.NewClient()

volcanoes, err := client.MonitoredVolcanoes(ctx)
for _, v := range volcanoes {
    if v.ColorCode.Rank() >= hans.Orange.Rank() {
        fmt.Println(v.Name, v.AlertLevel, v.ColorCode, v.Sent)
    }
}
```

| Call | Returns |
| --- | --- |
| `MonitoredVolcanoes` | the alert level and color code of every monitored volcano |
| `ElevatedVolcanoes` | the ones above `NORMAL` / `GREEN` |
| `USVolcanoes` | the facts about every US volcano: region, coordinates, elevation, threat, links |
| `VONAs` | the notices for aviation of the last year |
| `RecentNotices` | every notice of about the last month |
| `NewestNotice` | the full text of the last notice about a volcano, one section per volcano |
| `Notice` | the full text of any notice, from its identifier |
| `VONA` | the message for aviation of a VONA, from its identifier |

The API needs no credentials and only reads.

- `Sent` is a `hans.Time`, a `time.Time` that reads and writes Unix seconds. It is zero when a volcano never had a notice.
- `AlertLevel` and `ColorCode` are strings with constants. `ColorCode.Rank` orders them, `-1` for `UNASSIGNED`.
- `MonitoredVolcanoes` also lists a few whole regions, which have no `VNum`.
- `NewestNotice`, `Notice` and `VONA` return `ErrNotFound` for what HANS doesn't know.
- A request can hang and then fail, so every call tries up to three times. Other failures are an `*APIError` with the status code.
- `WithHTTPClient` and `WithBaseURL` replace the defaults. The default client gives up when response headers take more than 15 seconds.

The volcano numbers (`VNum`) are the ones [ashcam-go](https://github.com/wazazaby/ashcam-go) uses for the webcams.
