package main

// UserName is name of the user in portfolio
const UserName = "Abhilash Gnan"

// Blocks holds actual block data
var Blocks = []Block{
	// Projects page content
	&ProjectsBlock{
		Meta: Meta{
			Name:    "projects",
			Heading: "Projects",
		},
		Projects: []Project{
			{
				Title: "meatproxy",
				Desc:  "CLI to work on parallel coding sessions on the same repo, each in its own git worktree, with keyword search over past sessions. Written in Go.",
				Link:  "https://github.com/jan25/meatproxy",
			},
			{
				Title: "draw43",
				Desc:  "2D line drawing animation using Fourier series to draw a rose from math functions.",
				Link:  "https://github.com/jan25/draw43",
			},
			{
				Title: "vscode-timer",
				Desc:  "VS Code timer extension to take regular breaks from coding sessions.",
				Link:  "https://github.com/jan25/vscode-timer",
			},
			{
				Title: "Snap",
				Desc:  "Snapshot file testing tool written in Bash.",
				Link:  "https://github.com/jan25/snap",
			},
			{
				Title: "Termracer",
				Desc:  "Terminal-based touch typing tutor written in Go. Works completely offline.",
				Link:  "https://github.com/jan25/termracer",
			},
			{
				Title: "Move my files",
				Desc:  "Easy-to-use CLI tool to organize files on your computer written in Python.",
				Link:  "https://github.com/jan25/move-my-files",
			},
			{
				Title: "Changelog gen",
				Desc:  "CLI tool implemented in Elixir to automate generation of CHANGELOG file for GitHub repositories.",
				Link:  "https://github.com/jan25/changeloggen",
			},
			{
				Title: "Memory test",
				Desc:  "Test your short-term memory skills with this simple ReactJS game, inspired by a BBC Earth video.",
				Link:  "https://github.com/jan25/memory-test",
			},
			{
				Title: "Skripts",
				Desc:  "Execute Node.js scripts in a web browser and share them via unique links. Implemented with Node and Vue.js.",
				Link:  "https://github.com/jan25/skripts",
			},
			{
				Title: "HotRod",
				Desc:  "Jaeger's HotRod app rewritten in Python. Original demo app was written in Go.",
				Link:  "https://github.com/jan25/hotrod-python",
			},
			{
				Title: "Sudoku",
				Desc:  "React app with fairly difficult puzzles that are pre-generated using a Python script.",
				Link:  "https://github.com/jan25/sudoku",
			},
			{
				Title: "F1 Lights",
				Desc:  "Test your reaction times with Formula 1 lights, implemented with Vue.js.",
				Link:  "https://github.com/jan25/f1-lights",
			},
			{
				Title: "Track ISS",
				Desc:  "Web app for real-time tracking of the International Space Station, written in React.",
				Link:  "https://github.com/jan25/track-iss",
			},
			{
				Title: "Geo GraphQL API",
				Desc:  "Powerful recursive Geo taxonomy API. Imagine querying cities of a country and cities in neighboring countries and so on.",
				Link:  "https://github.com/jan25/geo-graphql",
			},
			{
				Title: "Shuffle",
				Desc:  "Shuffling algorithm written in TypeScript, inspired by a Spotify blog post on shuffling playlist songs without true randomness.",
				Link:  "https://github.com/jan25/shuffle",
			},
			{
				Title: "Game of life",
				Desc:  "React app showing Gosper's glider gun, one of the infinitely continuing patterns in Game of Life. R.I.P. Conway.",
				Link:  "https://github.com/jan25/gameoflife",
			},
			{
				Title: "Valen10",
				Desc:  "Breakout game with emojis and silly GIFs, implemented on Feb 14th. Written in vanilla JS with offline support.",
				Link:  "https://github.com/jan25/sandbox-2020/tree/master/valen10",
			},
			{
				Title: "Saint valentin",
				Desc:  "GPT-2-based Valentine's Day letter generator.",
				Link:  "https://github.com/jan25/saint-valentin",
			},
			{
				Title: "Portfolio",
				Desc:  "Minimal portfolio website using static HTML and Go templates. This website you're looking at is the live demo :)",
				Link:  "https://github.com/jan25/jan25.github.io",
			},
		},
	},
	// About page content
	&AboutBlock{
		Meta: Meta{
			Name:    "about",
			Heading: "About",
		},
		Paragraphs: []string{
			`👋 Hi there! I'm Abhilash. I'm most interested in developer tooling, CI/CD and observability — especially tools that make developers' lives easier and take the friction out of shipping software. Check out my <a href="/projects.html">Projects</a> and my <a href="https://github.com/jan25">GitHub</a>.`,

			`I work at <span class="past">Booking.com</span>, <span class="past">Works Applications</span>, Facebook. I'm currently focused on continuous releases of fb.com. I enjoy solving product and infrastructure problems at scale, contribute to open source software in my spare time and care about continuous learning and growth.`,

			`I'm an active runner and a 2-time marathoner (see <a href="https://www.meetup.com/run-hyderabad/" target="_blank">my meetup</a>). I also follow Formula 1 and football, listen to a ton of podcasts and enjoy travelling to new places.`,

			`I live in <span class="past">Singapore</span>, <span class="past">Amsterdam</span>, <span class="past">London</span>, SF Bay Area.`,

			`Kia Ora! I found the phrase in this <a href="https://www.youtube.com/watch?v=zVDu0tJHTnY" target="_blank">video</a>.`,
		},
	},
}

// FooterLinks holds data for page footer
var FooterLinks = []FooterLink{
	{
		Title: "Github",
		URL:   "https://github.com/jan25",
	},
	{
		Title: "Linkedin",
		URL:   "https://www.linkedin.com/in/%F0%9F%91%8B-abhilash-gnan-0108b2105/",
	},
	{
		Title: "Twitter",
		URL:   "https://twitter.com/abhilashgnan",
	},
}
