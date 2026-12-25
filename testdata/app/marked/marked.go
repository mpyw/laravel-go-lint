// Package marked holds texts of Console.Markup with tags that it prints as text.
package marked

import "go.laravel.com/console"

const grey = "<fg=grey>late</>"

// Cases each print one text.
var Cases = []func(*console.Console){
	func(c *console.Console) {
		c.Markup("<info>Done</info>") // want `Markup prints <info> as text, since it has no style of that name: write <fg=green> before the text and </> after it`
	},
	func(c *console.Console) {
		c.Markup("a <comment>b</> c") // want `Markup prints <comment> as text, since it has no style of that name: write <fg=yellow> before the text and </> after it`
	},
	func(c *console.Console) {
		c.Markup("<error>no</error>") // want `Markup prints <error> as text, since it has no style of that name: write <fg=white;bg=red> before`
	},
	func(c *console.Console) {
		c.Markup("<question>y</question>") // want `Markup prints <question> as text, since it has no style of that name: write <fg=black;bg=cyan> before`
	},
	func(c *console.Console) {
		c.Markup("<warning>7</warning>") // want `Markup prints <warning> as text`
	},
	func(c *console.Console) {
		c.Markup(grey) // want `Markup prints <fg=grey> as text, since it doesn't know fg=grey`
	},
	func(c *console.Console) {
		c.Markup("<fg=red;option=bold>x</>") // want `Markup prints <fg=red;option=bold> as text, since it doesn't know option=bold`
	},
	func(c *console.Console) {
		c.Markup("<options=bold,italic>x</>") // want `Markup prints <options=bold,italic> as text, since it doesn't know options=bold,italic`
	},
	func(c *console.Console) {
		c.Markup("<bg=sky-450>x</>") // want `Markup prints <bg=sky-450> as text, since it doesn't know bg=sky-450`
	},
	func(c *console.Console) {
		c.Markup("<fg=#ff88>x</>") // want `Markup prints <fg=#ff88> as text, since it doesn't know fg=#ff88`
	},
	func(c *console.Console) {
		c.Markup("<fg=#gggggg>x</>") // want `Markup prints <fg=#gggggg> as text, since it doesn't know fg=#gggggg`
	},
	func(c *console.Console) {
		c.Markup("<fg=pale-500>x</>") // want `Markup prints <fg=pale-500> as text, since it doesn't know fg=pale-500`
	},
	func(c *console.Console) {
		c.Markup("<fg=red;bold>x</>") // want `Markup prints <fg=red;bold> as text, since it doesn't know bold`
	},
	func(c *console.Console) {
		c.Markup("<fg=red;fg=blue>x</>") // want `Markup prints <fg=red;fg=blue> as text, since it gives one key twice`
	},
	func(c *console.Console) {
		c.Markup("<error> then <error>x</error>, <info>y</info>") // want `Markup prints <error> as text`
	},
	func(c *console.Console) {
		c.Markup("a <info>b <fg=red>c</> d</info>") // want `Markup prints <info> as text`
	},
	func(c *console.Console) {
		c.Markup("a <fg=red>b <comment>c</> d</>") // want `Markup prints <comment> as text`
	},
	func(c *console.Console) {
		c.Markup("<info>a <comment>b</> c</>") // want `Markup prints <info> as text`
	},
	func(c *console.Console) {
		(*console.Console).Markup(c, "\\a <info>x</info>") // want `Markup prints <info> as text`
	},
}

// Silent are texts that print as they are meant to.
var Silent = []func(*console.Console){
	func(c *console.Console) { c.Markup("<fg=red;bg=#f80;options=bold,underscore>x</>") },
	func(c *console.Console) {
		c.Markup("<fg=sky-400>x</> <bg=bright-blue>y</> <fg=#FF8800>z</> <fg=#f80>w</>")
	},
	func(c *console.Console) { c.Markup("app greet <name>") },
	func(c *console.Console) { c.Markup("Use <comment>...</comment> tags") },
	func(c *console.Console) { c.Markup("Use <info></info> or <fg=grey>…</> tags") },
	func(c *console.Console) { c.Markup("usage: build <error>") },
	func(c *console.Console) { c.Markup("write <fg=NAME> to color text") },
	func(c *console.Console) { c.Markup("usage: build <error> <fg=red>required</>") },
	func(c *console.Console) { c.Markup(`write <fg=NAME>, as in <fg=red>\<fg=red>x\</></>`) },
	func(c *console.Console) { c.Markup("write <fg=COLOR;options=...>text</>") },
	func(c *console.Console) { c.Markup("build <error> <name>x</>") },
	func(c *console.Console) { c.Markup("</> <error>") },
	func(c *console.Console) { c.Markup("build <info> x </comment>") },
	func(c *console.Console) { c.Markup("build <error> </comment></>") },
	func(c *console.Console) { c.Markup(`\<info>x</info>`) },
	func(c *console.Console) { c.Markup("<a href=x>y</a>") },
	func(c *console.Console) { c.Markup("x < y") },
	func(c *console.Console) { c.Markup("<a <info>x</info>") },
	func(c *console.Console) { c.Markup("<fg=nothing>x") },
	func(c *console.Console) { c.Markup("<x=1>y</> \\") },
	func(c *console.Console) { c.Markup(console.Escape("<info>x</info>")) },
	func(c *console.Console) { c.Line("<info>x</info>") },
	func(c *console.Console) {
		markup := c.Markup
		markup("<info>x</info>")
	},
}
