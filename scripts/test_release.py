import os
from pathlib import Path
from tempfile import TemporaryDirectory
from unittest import TestCase, mock
import json
import release


class ReleaseTests(TestCase):
    def setUp(self):
        tmp = TemporaryDirectory()
        self.addCleanup(tmp.cleanup)
        self.root = Path(tmp.name)
        self.assets = []
        for prefix, suffixes in release.PACKAGES.items():
            folder = self.root / prefix
            folder.mkdir()
            for suffix in suffixes:
                (folder / (prefix + suffix)).write_bytes(b"package")

    def test_missing_installer(self):
        next(self.root.glob("*/*arm64-setup.exe")).unlink()
        with self.assertRaises(ValueError):
            release.prepare(self.root)

    def test_checksum_mismatch(self):
        files = release.prepare(self.root)
        self.assertEqual(len(files), 13)
        assets = [dict(name=n, digest="sha256:"+release.digest(p), state="uploaded")
                  for n, p in files.items()]
        release.check_assets(assets, files)
        assets[0]["digest"] = "sha256:bad"
        with self.assertRaises(ValueError):
            release.check_assets(assets, files)

    @mock.patch.dict(os.environ, GH_TOKEN="test")
    @mock.patch("release.gh")
    def test_recover_interrupted_upload(self, gh):
        author = {"login": "SeredaLabs"}
        draft = dict(tag_name="v1.0.0", author=author, draft=True,
                     target_commitish="abc", body="<!-- automated-preview abc -->")
        def command(*args):
            if args[0] == "api":
                return json.dumps({
                    "user": author,
                    release.API+"/releases?per_page=100": [draft],
                    release.API+"/git/ref/heads/main": {"object": {"sha": "abc"}},
                    release.API+"/git/matching-refs/tags/v1.0.0": [],
                    release.API+"/releases/1": dict(draft, assets=self.assets),
                }[args[1]])
            if args[1] == "view":
                return json.dumps(dict(databaseId=1, author=author, isDraft=True,
                                       targetCommitish="abc"))
            if args[1] == "upload":
                for name in args[6:]:
                    path = Path(name)
                    self.assets.append(dict(name=path.name, state="uploaded",
                                            digest="sha256:"+release.digest(path)))
        gh.side_effect = command
        release.publish("v1.0.0", "abc", self.root)
        self.assertEqual(gh.call_args.args[0:3], ("release", "edit", "v1.0.0"))

    @mock.patch.dict(os.environ, GH_TOKEN="test")
    @mock.patch("release.api")
    @mock.patch("release.gh")
    def test_refuse_wrong_account_and_skip_existing_release(self, gh, api):
        api.return_value = {"login":"other"}
        with self.assertRaises(RuntimeError):
            release.publish("v1.0.0", "abc", self.root)
        api.side_effect = [{"login":"SeredaLabs"}, [{"tag_name":"v1.0.0", "draft":False}]]
        release.publish("v1.0.0", "abc", self.root)
        gh.assert_not_called()
