# portfolio-a-la-ssh

An SSH accessible terminal portfolio for [whoisxander.dev](https://whoisxander.dev).  
Built with Go, Bubble Tea, Lip Gloss, and Wish.

## Preview

![Animated preview of the SSH portfolio](preview/preview.gif)

## Overview

portfolio-a-la-ssh runs a small SSH server that opens directly into a polished keyboard driven TUI portfolio. It is not a fake command shell, visitors can tab through sections, browse projects, open details, and find contact links from inside their terminal.

```bash
ssh -p 2323 portfolio@term.whoisxander.dev
```

## Features

- Wish powered SSH server on port `2323`
- Bubble Tea TUI using the alternate screen
- Responsive layout for different terminal sizes
- Keyboard navigation with tabs, arrows, enter, escape, and quit controls
- Project browser with detail views and scroll indicators
- Read-only SQLite projects and profile content loaded from the Next.js CMS for each new SSH session
- CMS-managed primary stack in About and dynamic technology categories in Stack
- Experience & Education tab with career history, selected achievements and education
- OSC 8 terminal hyperlinks where supported
- Custom terminal styling inspired by the web portfolio
- Animated sidebar mascot

