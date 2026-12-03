# gitcm

`gitcm` generates a Git commit message from your staged diff and commits after you approve it. Currently it only supports a ChatGPT subscription by running the model through OpenCode, so it can reuse an OpenAI login backed by a ChatGPT Plus subscription without requiring an API key.

## Requirements

- Go 1.24 or newer to build from source
- Git
- OpenCode
- A ChatGPT Plus subscription connected to OpenCode

## Install

```sh
go build -o gitcm .
install -m 755 gitcm ~/.local/bin/gitcm
```

Ensure `~/.local/bin` is in your `PATH`.

## Configure

First connect OpenAI in OpenCode:

```sh
opencode auth login
```

Select OpenAI and complete the ChatGPT login. Then configure the OpenCode model used by `gitcm`:

```sh
gitcm setup
```

The current default is `openai/gpt-5.6-sol`. Override it with a model available to your OpenCode login:

```sh
gitcm setup --model openai/gpt-5.6-sol
opencode models openai
```

OpenCode may list models that are not enabled for every ChatGPT account. If a selected model is unavailable, `gitcm` reports OpenCode's error so you can choose another. Configuration is stored at `$XDG_CONFIG_HOME/gitcm/config.json` (usually `~/.config/gitcm/config.json`).

## Use

Stage the exact changes that belong in the commit, then run `gitcm`:

```sh
git add x.c
gitcm
```

The proposed message is shown before committing. Press Enter or type `y` to commit, `n` to cancel, or `e` to edit it with `$VISUAL` or `$EDITOR`.

Useful modes:

```sh
gitcm --print                 # generate only
gitcm --yes                   # generate and commit without confirmation
gitcm --model openai/gpt-5.6-sol # override the configured model once
```

Only staged changes from `git diff --cached` are included in the OpenCode prompt. OpenCode then sends that prompt using its connected OpenAI account. The diff is limited to 100 KiB to avoid low-quality requests.

## Screenshots

![Example Usage](/assets/example-usage.png)
