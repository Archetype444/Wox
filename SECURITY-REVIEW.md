# Plugin transport and dependency security review

The Node and Python plugin hosts previously listened on all interfaces. Their control protocol is intended for the native Wox process on the same computer. Both hosts now bind only to `127.0.0.1` and reject connections carrying a browser `Origin` header. Normal native-client connections continue to work. This reduces network and browser exposure; it is not authentication against malicious software already running as the same user.

Plugin archive extraction uses fastzip 0.2.1 with `SymlinkPolicyContain`. Regression tests cover a pre-existing symlink redirecting writes outside the destination and an archive that tries to install an escaping symlink. Existing Windows archive-separator support remains tested. See the maintainer's advisory GHSA-8gwq-33fg-g56p.

The Node WebSocket implementation is updated to ws 8.23.1. The Go WebSocket client uses the upstream masking-key fix at d67f41855da4. The Go toolchain is patched within the existing 1.26 release line to 1.26.11. Affected Go networking, image, cryptography, compression, text and Markdown modules are updated without changing the application protocol.

The Go vulnerability database reports no affected module versions in the updated core module. Full platform compilation and reachable-code checking run in the Security regressions workflow. The local checks also exercise archive containment, the Node build and host tests, and Python host tests using the locked websockets 14.1 runtime and version 16.0.

Some advisory matches describe code the application does not use. For example, the Goldmark HTML-renderer issue does not describe Wox's native Markdown rendering; the dependency is updated defensively. The imaging advisory GHSA-q7pp-wcgr-pffx concerns Grayscale, which Wox does not call. Python SDK advisory matches concern its optional development/publishing environment; the runtime SDK declares no external dependencies. Development-tool matches remain visible for maintenance rather than being represented as proven application exploits.

These changes apply to source builds from this fork. They do not update an installed upstream Wox binary or publish a replacement signed installer.
