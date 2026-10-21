import pathlib
import subprocess
import tempfile
import unittest

CHECK = pathlib.Path(__file__).with_name('check-tracked.py').resolve()

class TrackedFilesTest(unittest.TestCase):
    def test_sensitive_forced_add_is_blocked_but_source_is_allowed(self):
        with tempfile.TemporaryDirectory() as folder:
            root = pathlib.Path(folder)
            subprocess.run(['git', 'init', '-q'], cwd=root, check=True)
            for name in ['.env.production', 'private.key', 'data/vodly.db', '.tools/local.txt', 'credentials.json']:
                p = root / name
                p.parent.mkdir(parents=True, exist_ok=True)
                p.write_text('test fixture only')
                subprocess.run(['git', 'add', '--', name], cwd=root, check=True)
                for flags in [[], ['--staged']]:
                    result = subprocess.run(['python3', str(CHECK), *flags], cwd=root, capture_output=True)
                    self.assertNotEqual(result.returncode, 0, name)
                subprocess.run(['git', 'rm', '--cached', '--', name], cwd=root, check=True, capture_output=True)
            (root / 'main.go').write_text('package main')
            subprocess.run(['git', 'add', 'main.go'], cwd=root, check=True)
            result = subprocess.run(['python3', str(CHECK), '--staged'], cwd=root, capture_output=True)
            self.assertEqual(result.returncode, 0, result.stdout.decode())

if __name__ == '__main__':
    unittest.main()
