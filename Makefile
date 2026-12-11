_APPLICATION_NAME := raphael
_APPLICATION_VERSION_MAJOR := 1
_APPLICATION_VERSION_MINOR := 1
_APPLICATION_VERSION_PATCH := 0
_APPLICATION_VERSION=$(_APPLICATION_VERSION_MAJOR).$(_APPLICATION_VERSION_MINOR).$(_APPLICATION_VERSION_PATCH)
_APPLICATION_DESCRIPTION := A simple tool to apply geometric transformations on top of an image.
_APPLICATION_COPYRIGHT := 2025-2026 © Andrea Funtò
_APPLICATION_LICENSE := MIT
_APPLICATION_LICENSE_URL := https://opensource.org/license/mit/
_APPLICATION_MAINTAINER=dihedron.dev@gmail.com
_APPLICATION_VENDOR=dihedron.dev@gmail.com
_APPLICATION_PRODUCER_URL=https://github.com/dihedron/
_APPLICATION_DOWNLOAD_URL=$(_APPLICATION_PRODUCER_URL)$(_APPLICATION_NAME)
_APPLICATION_METADATA_PACKAGE=$$(grep "module .*" go.mod | sed 's/module //gi')/metadata
#_APPLICATION_DOTENV_VAR_NAME=

include help.mk
include go.mk
include release.mk
-include custom.mk
-include _test/test.mk
