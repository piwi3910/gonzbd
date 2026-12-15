// Package arr is the Sonarr v4 / Radarr v5 integration suite (GONZBD-64).
//
// TestArrIntegration starts gonzbd, a fixtures container (a test Usenet
// server and a Newznab indexer, see newsd), Sonarr and Radarr in Docker and
// drives them through their HTTP APIs: add gonzbd as a SABnzbd download
// client, grab a good release, watch the queue and expect one import. Then
// grab releases that fail with three different reason codes (an article gone,
// an archive nobody has the password for, an unwanted file; GONZBD-206) and
// expect each to be marked failed with the code in the message, blocklisted,
// and searched again ("redownload failed" is on). It records which SABnzbd modes the
// applications used (from gonzbd's request log) in a JSON file that
// `go run ./test/arr/cmd/matrix` turns into docs/compatibility-matrix.md.
//
// The test skips unless GONZBD_ARR_IT=1. It needs Docker, internet access
// (Sonarr and Radarr fetch series and movie metadata from their public
// metadata services) and the SABnzbd API of gonzbd. The environment
// variables are listed below.
//
// Environment:
//
//	GONZBD_ARR_IT=1                  enable the suite
//	GONZBD_ARR_GONZBD_IMAGE          prebuilt gonzbd image (default: build the repository Dockerfile)
//	GONZBD_ARR_FIXTURES_IMAGE        prebuilt fixtures image (default: build test/arr/Dockerfile.fixtures)
//	GONZBD_ARR_SONARR_IMAGE          Sonarr image (default: the pinned linuxserver v4 image)
//	GONZBD_ARR_RADARR_IMAGE          Radarr image (default: the pinned linuxserver v5 image)
//	GONZBD_ARR_OUT                   output directory for results.json and logs (default test/arr/out)
//	GONZBD_ARR_APPS                  comma separated subset of "sonarr,radarr" (default both)
//	GONZBD_ARR_KEEP=1                leave containers running for inspection
//
// gonzbd is started with GONZBD_API_KEY and GONZBD_NZB_KEY set to random keys
// so the test knows the main key to give Sonarr and Radarr.
package arr
