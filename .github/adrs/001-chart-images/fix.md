# The chart asks for images that nobody published

Status: proposed, 29 December 2026. Written by reading the code at main (0eac8605) and looking on Docker Hub. Nothing is built, and no chart was installed or downloaded.

## What is wrong

A user who installs KAOS 0.8.11 with `kaos system install` or Helm gets the chart from the public index. That chart asks for these images:

- **`kaos-memory-service:0.4.8-dev`**: isn't on Docker Hub, so a MemoryStore can't start. No release job ever changes this version. It has been in the chart since 4 July (856eab23).
- **`kaos-mcp-pctx-codemode` and `kaos-mcp-fastmcp-codemode`**: no job publishes them, so an MCPServer with code mode can't start.
- **The operator, the agent and python-string at `0.8.10-dev`**, and not at 0.8.11. They exist and work today: they were built from 0361a470, the same commit as 0.8.11. A `-dev` tag moves with each push to main, so 2 installs of 1 release can differ.
- **`kaos-mcp-server`**: isn't published either, but no code reads this setting. It can go.

## Why

- **The chart is packaged twice.** `release.yaml`, job `build-helm`, writes the release version into the chart and attaches it to the GitHub release. `reusable-docs.yaml`, step "Package Helm chart", packages it again for the public index and writes no version into it. The 2 files of 0.8.11 have different checksums.
- **The public chart goes out first.** `publish-docs` waits only for `validate`. For 0.8.11 the chart was made at 16:55 and the images came at 17:05. If the tests fail, the chart is out anyway.
- **The cluster tests can't see it.** They build all images themselves and set their names by hand (`operator/Makefile`, lines 131 to 138).

## The fix, in 5 commits

1. **Remove `mcpServer`** from `values.yaml`, `operator-configmap.yaml`, `operator/Makefile`, `suite_test.go`, `build-push-images.sh`, the 2 test workflows and the 3 docs pages.
2. **Write the version in 1 place.** A script, `operator/hack/set-chart-version.sh VERSION`, takes the place of the `sed` lines in `build-helm` and `bump-version`, and `reusable-docs.yaml` calls it before it packages. 1 line covers all images of ours, the memory service too:

   ```sh
   sed -i -E "s#(axsauze/kaos-[a-z-]+):[0-9][^\"[:space:]]*#\1:$VERSION#; s#^( *tag: *)[0-9][^\"[:space:]]*#\1$VERSION#" operator/chart/values.yaml
   ```

   I ran it on a copy of `values.yaml` with 9.9.9. It changed the 6 image lines of ours and the tag of the operator, and none of the 4 images from others.
3. **Publish the 2 code-mode images.** `reusable-build-images.yaml` repeats the same 2 jobs for each image. 1 build job and 1 merge job with a list of images take their place, and the 2 new ones are 2 more entries. The base images and pctx exist for Intel and ARM.
4. **Package the public chart after the images.** `publish-docs` in `release.yaml` also waits for `build-images`. Before packaging, the release checks each `axsauze/` image of the chart with `docker buildx imagetools inspect`, and stops if one is missing.
5. **Catch it in a pull request.** A step in `go-tests.yaml` compares the image names in the chart with those that `reusable-build-images.yaml` builds. That workflow also has to run when the build file changes.

## How we know that it works

- **Red before, green after:** the comparison of commit 5 finds 3 names on today's main: the 2 of code mode and `kaos-mcp-server`. I ran it. After commits 1 and 3 it has to find none.
- **The version script,** run with 9.9.9 on a copy, leaves no other version at an image of ours, and doesn't touch the images of others.
- **The full test** on the pull request stays green.
- **After the next release:** `helm show values` of the public chart names only images of that version, and each is on Docker Hub. Then a MemoryStore and a code-mode server start from a default install in a cluster.

## Until then

0.8.11 itself can't be mended, since its chart is out. A user can set the memory image by hand:

```sh
kaos system install --set defaultImages.memoryService=axsauze/kaos-memory-service:0.8.11
```

Code mode has no such way, since no image exists. It needs release 0.8.12.

## What it needs

- **A yes** to build it, push it as a pull request, merge it and release 0.8.12.
- **Possibly 1 step of the host user:** the 2 new names don't exist on Docker Hub. The first push normally creates them. If the login of GitHub may not create any, or new ones start as private, only the owner of the account can change that.

## Left out

- `docs/reference/docker-images.md` and `installation.md` are old in more than this: they name `latest` tags and a `python/Dockerfile` that's gone. Commit 1 only touches the lines on `mcpServer`.
- pctx and FastMCP are installed without a fixed version, as the agent's packages are. That is the cause behind the crash of 424, and a piece of its own.
