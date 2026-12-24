package disk

import "go.laravel.com/laraveltest"

// Assertions are the calls that a test makes on a disk. One with a want fails the
// test each time.
var Assertions = []func(files *laraveltest.Disk){
	func(files *laraveltest.Disk) {
		files.AssertExists("/avatars/1.png") // want `invalid argument: storage paths are relative, with no backslashes or control characters$`
	},
	func(files *laraveltest.Disk) {
		files.AssertMissing("/avatars/1.png") // want `invalid argument: storage paths are relative, with no backslashes or control characters$`
	},
	func(files *laraveltest.Disk) {
		files.AssertContents("../secret.txt", "x") // want `invalid argument: storage paths can't climb with \.\.$`
	},
	func(files *laraveltest.Disk) { files.AssertExists("avatars/1.png") },
	func(files *laraveltest.Disk) { files.AssertMissing("avatars/2.png") },
	func(files *laraveltest.Disk) { files.AssertContents("avatars/1.png", "x") },
}
