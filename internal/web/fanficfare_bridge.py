"""Bookbooru's tiny bridge around the installed FanFicFare package.

It changes no FanFicFare code. It asks Story.getAllMetadata() for real lists
only when FanFicFare's CLI is writing its JSON metadata inventory. EPUB and
titlepage rendering still receive their normal string values.
"""
import inspect
import os
import sys
from urllib.parse import urlparse

from fanficfare.story import Story
import fanficfare.cli
from fanficfare import exceptions
from fanficfare.fetchers.base_fetcher import FetcherResponse
from fanficfare.fetchers.fetcher_requests import RequestsFetcher

_original_get_all_metadata = Story.getAllMetadata


def _lossless_cli_metadata(self, *args, **kwargs):
    caller = inspect.currentframe().f_back
    if caller is not None and caller.f_globals.get("__name__") == "fanficfare.cli":
        kwargs["keeplists"] = True
    return _original_get_all_metadata(self, *args, **kwargs)


Story.getAllMetadata = _lossless_cli_metadata

_browser_proxy = os.environ.get("BOOKBOORU_FFF_FFN_PROXY", "").strip()
if _browser_proxy:
    import requests

    _original_request = RequestsFetcher.request

    def _ffn_browser_request(self, method, url, headers=None, parameters=None, json=None):
        host = (urlparse(url).hostname or "").lower()
        if host not in ("fanfiction.net", "www.fanfiction.net", "m.fanfiction.net") or method != "GET":
            return _original_request(self, method, url, headers=headers, parameters=parameters, json=json)
        try:
            response = requests.get(_browser_proxy, params={"url": url}, timeout=130)
        except Exception as exc:
            raise exceptions.HTTPErrorFFF(url, 502, str(exc), b"")
        if response.status_code >= 400:
            raise exceptions.HTTPErrorFFF(url, response.status_code, response.reason or "browser fetch failed", response.content)
        return FetcherResponse(response.content, url, False, None)

    RequestsFetcher.request = _ffn_browser_request

if __name__ == "__main__":
    fanficfare.cli.main(sys.argv[1:])
