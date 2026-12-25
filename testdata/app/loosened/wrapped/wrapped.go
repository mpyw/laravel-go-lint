// Command wrapped calls the function of an application's options in another one, which takes
// the default middleware out first.
package main

import "example.com/app/app/loosened/bare"

func main() { _ = bare.Wrap(bare.Options()) }
