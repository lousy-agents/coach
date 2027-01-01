package reviewsandbox

// pinnedFile is one download, checked by its SHA-256 before use. member is the file to take out of an archive, and
// into where a whole package goes under node_modules.
type pinnedFile struct {
	url    string
	sha256 string
	member string
	into   string
}

// These are the study's pins of what the images hold. Changing one changes the images' tag.
const (
	CoachVersion      = "v0.18.0"
	CoachCommit       = "9a40f8a9709b97ad9628e46ae990cad3a827191c"
	TypeScriptVersion = "7.0.2"
	AgentName         = "claude-code"
	AgentVersion      = "2.1.358"
)

const (
	npmRegistry   = "https://registry.npmjs.org/"
	coachReleases = "https://github.com/lousy-agents/coach/releases/download/" + CoachVersion + "/"
	jqReleases    = "https://github.com/jqlang/jq/releases/download/jq-1.8.1/"
)

type architecture struct {
	claude, jq, coach pinnedFile
	// coachBinary is the SHA-256 of the executable inside the release archive.
	coachBinary string
	node        []pinnedFile
}

var everywhere = []pinnedFile{
	{url: npmRegistry + "typescript/-/typescript-7.0.2.tgz", sha256: "da2513f4b95176d6dde8b51aab7afe8a927656c9d277369793f77f7e59371c08", into: "typescript"},
	{url: npmRegistry + "@types/node/-/node-24.19.5.tgz", sha256: "e4fdf54226e020848c345f00efb9cd0fb698510e0365569103e11da894b3f27a", into: "@types/node"},
	{url: npmRegistry + "undici-types/-/undici-types-7.24.6.tgz", sha256: "2abf595a86b87dd22951218848ec4ad89c018db0e656716dc04b8b2f9290a0f4", into: "undici-types"},
}

// architectures are keyed by Docker's name for the server's architecture.
var architectures = map[string]architecture{
	"amd64": {
		claude:      pinnedFile{url: npmRegistry + "@anthropic-ai/claude-code-linux-x64/-/claude-code-linux-x64-2.1.358.tgz", sha256: "2da49c7c61ec87f27789f9f2e0cbd40b39a1dffa156f10df74c3e674cd83368a", member: "package/claude"},
		jq:          pinnedFile{url: jqReleases + "jq-linux-amd64", sha256: "020468de7539ce70ef1bceaf7cde2e8c4f2ca6c3afb84642aabc5c97d9fc2a0d"},
		coach:       pinnedFile{url: coachReleases + "coach_linux_x86_64.tar.gz", sha256: "e9fea8786a721c84fca71efcaab7a2d175c2d95c28f33885b8fa0299e0ba0af0", member: "coach"},
		coachBinary: "4f264e776c6bbd33f73c10a8c04fc798c9efd22f39f427bc601c4f8b53594260",
		node: []pinnedFile{{
			url:    npmRegistry + "@typescript/typescript-linux-x64/-/typescript-linux-x64-7.0.2.tgz",
			sha256: "7ecad6f67377e831856367ab062ef394f21506a611405bf8ac0ff039348637d3", into: "@typescript/typescript-linux-x64",
		}},
	},
	"arm64": {
		claude:      pinnedFile{url: npmRegistry + "@anthropic-ai/claude-code-linux-arm64/-/claude-code-linux-arm64-2.1.358.tgz", sha256: "481284aeba50821b2ba3dbd10a9e94e348f85ccc3133b9b8b50ac80123693844", member: "package/claude"},
		jq:          pinnedFile{url: jqReleases + "jq-linux-arm64", sha256: "6bc62f25981328edd3cfcfe6fe51b073f2d7e7710d7ef7fcdac28d4e384fc3d4"},
		coach:       pinnedFile{url: coachReleases + "coach_linux_arm64.tar.gz", sha256: "e9e556a7729d514482124770e6bedc5451ff54a814a155e46351d15ab0badfba", member: "coach"},
		coachBinary: "dcc16240e53b2bfb608e7fff4729062a9f21ee6a177e2a6f5f5f47c2b5fa1cb8",
		node: []pinnedFile{{
			url:    npmRegistry + "@typescript/typescript-linux-arm64/-/typescript-linux-arm64-7.0.2.tgz",
			sha256: "c83d931ac9dd7549cde6e71246aa9d6a9812843023df3e277fe3b5dcf41dd0ea", into: "@typescript/typescript-linux-arm64",
		}},
	},
}

// CoachBinaries is the SHA-256 of the pinned coach executable for each architecture.
func CoachBinaries() map[string]string {
	hashes := map[string]string{}
	for name, architecture := range architectures {
		hashes[name] = architecture.coachBinary
	}
	return hashes
}
