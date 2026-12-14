package generator

type Family struct {
	Name    string
	Author  string
	License string
	URL     string
}

var families = map[string]Family{
	"bios": {
		Name:    "bios",
		Author:  "IBM",
		License: "CC BY-SA 4.0",
		URL:     "https://github.com/farsil/ibmfonts/blob/master/LICENSE",
	},
	"bitocra": {
		Name:    "bitocra",
		Author:  "Aaron Christianson",
		License: "OFL-1.1",
		URL:     "https://github.com/ninjaaron/bitocra",
	},
	"cherry": {
		Name:    "cherry",
		Author:  "camille",
		License: "0BSD",
		URL:     "https://github.com/turquoise-hexagon/cherry",
	},
	"cga": {
		Name:    "cga",
		Author:  "IBM",
		License: "CC BY-SA 4.0",
		URL:     "https://github.com/farsil/ibmfonts/blob/master/LICENSE",
	},
	"clean": {
		Name:    "clean",
		Author:  "Dale Schumacher",
		License: "MIT",
	},
	"cozette": {
		Name:    "cozette",
		Author:  "Ines",
		License: "MIT",
		URL:     "https://github.com/the-moonwitch/Cozette",
	},
	"creep": {
		Name:    "creep",
		Author:  "romeovs",
		License: "MIT",
		URL:     "https://github.com/romeovs/creep",
	},
	"ega": {
		Name:    "ega",
		Author:  "IBM",
		License: "CC BY-SA 4.0",
		URL:     "https://github.com/farsil/ibmfonts/blob/master/LICENSE",
	},
	"galmuri": {
		Name:    "galmuri",
		Author:  "Lee Minseo",
		License: "OFL-1.1",
		URL:     "https://github.com/quiple/galmuri",
	},
	"haxor": {
		Name:    "haxor",
		Author:  "ucw.cz",
		License: "GPLv2+",
		URL:     "https://github.com/metan-ucw/fonts",
	},
	"helvetica": {
		Name:    "helvetica",
		Author:  "Adobe",
		License: "permissive",
		URL:     "https://github.com/ha1tch/bdf-fonts/blob/main/fonts/helvR12.bdf",
	},
	"ibm-437": {
		Name:    "ibm-437",
		Author:  "IBM",
		License: "CC BY-SA 4.0",
		URL:     "https://github.com/farsil/ibmfonts/blob/master/LICENSE",
	},
	"kenney": {
		Name:    "kenney",
		Author:  "kenney.nl",
		License: "CC0",
		URL:     "https://kenney.nl/assets/kenney-fonts",
	},
	"knxt": {
		Name:    "knxt",
		Author:  "Konstantin Bytensky",
		License: "public domain",
		URL:     "https://github.com/ha1tch/bdf-fonts",
	},
	"leovilok": {
		Name:    "leovilok",
		Author:  "lvgx",
		License: "unlicensed",
		URL:     "https://github.com/leovilok/fonts",
	},
	"mda": {
		Name:    "mda",
		Author:  "IBM",
		License: "CC BY-SA 4.0",
		URL:     "https://github.com/farsil/ibmfonts/blob/master/LICENSE",
	},
	"monomacs": {
		Name:    "monomacs",
		Author:  "Bradley Jones",
		License: "OFL-1.1",
		URL:     "https://github.com/brdjns-zz/monomacs",
	},
	"peep": {
		Name:    "peep",
		Author:  "Zevv",
		License: "MIT",
		URL:     "https://github.com/netyaroze/zevv-peep/blob/master/LICENSE",
	},
	"scientifica": {
		Name:    "scientifica",
		Author:  "Akshay Oppiliappan",
		License: "OFL-1.1",
		URL:     "https://github.com/oppiliappan/scientifica/blob/master/LICENSE",
	},
	"spleen": {
		Name:    "spleen",
		Author:  "Frederic Cambus",
		License: "BSD 2-Clause",
		URL:     "https://github.com/fcambus/spleen",
	},
	"spleentt": {
		Name:    "spleentt",
		Author:  "Tommy Thorn",
		License: "BSD 2-Clause",
		URL:     "https://github.com/tommythorn/spleentt-5x8-font",
	},
	"tahoma": {
		Name:    "tahoma",
		Author:  "The Wine Project",
		License: "LGPL 2.1",
		URL:     "https://gitlab.winehq.org/wine/wine",
	},
	"terminus": {
		Name:    "terminus",
		Author:  "Dimitar Zhekov",
		License: "OFL-1.1",
		URL:     "https://sourceforge.net/projects/terminus-font/",
	},
	"tom-thumb": {
		Name:    "tom-thumb",
		Author:  "Raccoon",
		License: "CC0",
		URL:     "https://robey.lag.net/2010/01/23/tiny-monospace-font.html",
	},
	"ucs": {
		Name:    "ucs",
		Author:  "",
		License: "public domain",
		URL:     "https://www.cl.cam.ac.uk/~mgk25/ucs-fonts.html",
	},
	"unifontex": {
		Name:    "unifontex",
		Author:  "stgiga",
		License: "GPL-2.0",
		URL:     "https://github.com/stgiga/UnifontEX",
	},
	"vga": {
		Name:    "vga",
		Author:  "IBM",
		License: "CC BY-SA 4.0",
		URL:     "https://github.com/farsil/ibmfonts/blob/master/LICENSE",
	},
	"zx": {
		Name:    "zx-spectrum",
		Author:  "Amstrad plc",
		License: "proprietary",
		URL:     "https://github.com/ha1tch/bdf-fonts/blob/main/sinclair/SINCLAIR.txt",
	},
}
