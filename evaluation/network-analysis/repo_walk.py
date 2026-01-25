from git import Repo
from tqdm import tqdm


class RepoWalker:
    def __init__(self, repo_path):
        self.repo = Repo(repo_path)
        assert not self.repo.bare

    def walk(self, fn, n=0):
        current_branch = self.repo.active_branch.name
        commits = list(reversed(list(self.repo.iter_commits("HEAD"))))
        result_map = {}
        commit_map = {}
        i = 0
        for commit in tqdm(commits, desc="Processing Commits"):
            self.repo.git.checkout(commit.hexsha, force=True)
            commit_map[commit.hexsha] = commit
            result_map[commit.hexsha] = fn(commit)
            i += 1
            if i == n:
                break
        self.repo.git.checkout(current_branch)
        return result_map, commit_map
