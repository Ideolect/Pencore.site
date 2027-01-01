# pencore.site

The Pencore website, and behind it the Pencore console, open to anyone, with a made-up company in it. Visitors look at every page; nobody can change anything.

Pencore finds security weaknesses in a company's infrastructure and proves them on an isolated copy, never on the live system. This repository holds what puts its console on the web. The product itself is not here.

## How it works

`main.go` is the only program a visitor talks to. When it starts, it:

1. opens a private Pencore server on the container's own loopback address,
2. lets Pencore read the company in `sample/`, as it would read a real one,
3. opens the console, and answers the public port.

The website in `web/` is built into the same program and answers `/`. The map on it reads the same console.

The numbers on the page are therefore what Pencore found in `sample/`. None is written by hand. Nothing is stored: each start reads the sample again.

| Request | Answer |
|---|---|
| `/` and `/site/` | The website. It stores nothing; its form writes an email in the visitor's own mail app |
| A page, or reading data with GET | Passed on with a viewer key that never leaves the container |
| POST, PUT, PATCH, DELETE | Refused |
| Sign-in, keys, members, exports, administration | Closed |

Sample Bank is invented. Its names, numbers and passwords are test strings and open nothing.

## Run the checks

Needs Go, in the release that `go.mod` names or newer.

```
go vet .
go test .
```

## Put it on Azure

Needs a Linux machine with Docker, an Azure subscription, and a GitHub sign-in (`gh auth login`) that can read the releases of `Ideolect/Pencore`.

```
export AZURE_SUBSCRIPTION_ID=<your subscription id>
export AZURE_TENANT_ID=<your tenant id>
bash deploy/azure.sh
```

The script asks you to sign in to Azure, builds the container, tries it on your machine, and then opens it on Azure Container Apps. It prints the address at the end. Run it again to repair or update the demo.

To use your own domain, run the next line and add the two DNS records it prints:

```
bash deploy/azure.sh domain example.com
```

To remove everything the script made on Azure:

```
bash deploy/azure.sh delete
```

## Security

Found a way to change something through the demo, or to reach a closed part? Write to startup@ideolect.site.

## Licence

All rights reserved. See [LICENSE](LICENSE). The fonts in `web/` are [Sora](web/sora-LICENSE.txt) and [JetBrains Mono](web/jetbrains-mono-LICENSE.txt), under the SIL Open Font License. The animations use [GSAP](https://gsap.com) under its [standard licence](https://gsap.com/standard-license), and the icons are from [Lucide](https://lucide.dev), under the ISC licence.
