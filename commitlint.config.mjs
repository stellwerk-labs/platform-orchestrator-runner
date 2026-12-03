export default {
  extends: ['@commitlint/config-conventional'],
  // commitlint skips "Merge branch ..." by itself. A merge commit that says what it integrates is a merge all the same.
  ignores: [(message) => message.startsWith('merge: ')],
  rules: {
    'body-max-line-length': [1, 'always', 100],
  },
};
