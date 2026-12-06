# Hardcover Quotes - HCQ
Go program to fetch a random quote from your [hardcover.app](https://hardcover.app/join?referrer_id=28377) reading journals and output it to your terminal (think message of the day or on initial shell invocation).

ps. add me on hardcover 🤓 [https://hardcover.app/@countmancy](https://hardcover.app/@countmancy?referrer_id=28377)

## Requirements
- hardcover.app api key stored in the env var `HARDCOVER_API_TOKEN`
  - Token with necessary read-only permissions can be generated directly from this [link:](https://hardcover.app/account/api/keys/new?scope=read:me+read:library+read:journal+read:catalog)

## Installation
 Grab the [latest binary release](https://github.com/GianniBYoung/hardcover-quotes/releases/latest) or install via `go`:

`go install github.com/GianniBYoung/hardcover-quotes/cmd/hcq@latest`

## Usage and Applications
- `hcq` will output a formatted string to `stdout`
- A webhook will be sent if the env var `HCQ_WEBHOOK_URL` is set
- If the quote has a location set in your reading journal it is printed below the quote (e.g. `p. 11 of 464` or `26%`) and included as `location` in the webhook payload
![Hardcover Quotes Screenshot](assets/standard.png)
- Pipe it to `lolcat` or `cowsay` for more fun!
- Set the MOTD(message of the day)
- Print a quote upon shell invocation!
- Send a webhook to a service such as [trml for displaying the quote on an e-ink display!](https://usetrmnl.com)

```bash
[[ $SHLVL -le 1 ]] && hcq
```

![Hardcover Quotes Screenshot](assets/lolcat.png)

## TRMNL Plugin
[`trmnl/`](trmnl) contains a private [TRMNL](https://usetrmnl.com) plugin that shows your latest Hardcover quote (with its page or percent location) on an e-ink display. It polls the Hardcover API directly, so `hcq` is not needed.

1. Create a private plugin in TRMNL using the polling strategy and settings from [`trmnl/settings.yml`](trmnl/settings.yml)
2. Paste each `.liquid` file into the matching tab of the markup editor
3. Set your Hardcover API key in the plugin's `API Key` field (never commit it)

## Configuration Options
### Environmental Variables
- `HARDCOVER_API_TOKEN` -> required to set be able to access your profile and retrieve quotes
- `HCQ_WEBHOOK_URL` -> If set, will send a POST request to the specified URL with the quote
- `HCQ_INFO_LEVEL` -> increase the verbosity for debugging
  - `debug`
  - `info`
  - `warning`

## Inspiration
Links to some projects that inspired me to start this project, check them out!

- [koblime - exporting highlights from kobo devices](https://kobli.me)
  - This program is pretty cool and helps keep track of highlights but offers little in the way of syncing to other platforms at the moment

- [Spotify Recently Played README](https://github.com/JeffreyCA/spotify-recently-played-readme)
  - Eventually I want to hook something up to my GitHub profile to dynamically update it with a quote generated from HCQ

## Contributing
Contributions appreciated!

Take a look at the issues, submit feature requests, submit Pull requests etc
