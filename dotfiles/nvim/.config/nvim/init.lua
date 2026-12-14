-- Set leader key FIRST
vim.g.mapleader = ' '
vim.g.maplocalleader = ' '

-- Load config modules (options, keymaps, autocmds)
require("config.options")
require("config.keymaps")
require("config.autocmds")

-- Bootstrap lazy.nvim
local lazypath = vim.fn.stdpath("data") .. "/lazy/lazy.nvim"
-- Pin the plugin manager itself: cloning or reusing a moving branch would make
-- every workstation startup depend on whatever upstream publishes next.
local lazy_commit = "85c7ff3711b730b4030d03144f6db6375044ae82" -- v11.17.5
if not vim.loop.fs_stat(lazypath) then
  vim.fn.system({
    "git", "clone", "--filter=blob:none",
    "https://github.com/folke/lazy.nvim.git",
    lazypath
  })
  if vim.v.shell_error ~= 0 then
    error("failed to clone lazy.nvim")
  end
  vim.fn.system({ "git", "-C", lazypath, "checkout", lazy_commit })
  if vim.v.shell_error ~= 0 then
    error("failed to checkout pinned lazy.nvim commit")
  end
else
  local lazy_head = vim.fn.system({ "git", "-C", lazypath, "rev-parse", "HEAD" })
  if vim.v.shell_error ~= 0 or vim.fn.trim(lazy_head) ~= lazy_commit then
    error("lazy.nvim is not at pinned commit " .. lazy_commit .. "; refusing to load a mutable plugin manager")
  end
end
vim.opt.rtp:prepend(lazypath)

require("lazy").setup("plugins", {
  rocks = { enabled = false },
})

vim.lsp.config('pyright', {})
vim.lsp.config('bashls', {})
vim.lsp.config('lua_ls', {
  settings = { Lua = { diagnostics = { globals = { 'vim' } } } }
})

vim.lsp.enable({ 'pyright', 'bashls', 'lua_ls' })
local matugen_ok = pcall(require, "matugen-theme")
if not matugen_ok then
  vim.notify("matugen theme unavailable; using default colorscheme", vim.log.levels.WARN)
end
