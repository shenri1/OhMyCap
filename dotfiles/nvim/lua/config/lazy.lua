-- Written by ohmycap. The first start downloads lazy.nvim and the plugins.
local path = vim.fn.stdpath('data') .. '/lazy/lazy.nvim'
if not vim.uv.fs_stat(path) then
  local out = vim.fn.system({ 'git', 'clone', '--filter=blob:none', '--branch=stable',
    'https://github.com/folke/lazy.nvim.git', path })
  if vim.v.shell_error ~= 0 then
    error('Could not download lazy.nvim:\n' .. out)
  end
end
vim.opt.rtp:prepend(path)

local spec = { { 'LazyVim/LazyVim', import = 'lazyvim.plugins' } }

-- Language servers come from the Languages page, not from Mason. Only the
-- installed ones start, each with LazyVim's extra for its language.
local servers = {}
for _, s in ipairs({
  { 'basedpyright-langserver', 'basedpyright', 'python' },
  { 'ruff', 'ruff' },
  { 'jdtls', 'jdtls', 'java' },
  { 'gopls', 'gopls', 'go' },
  { 'clangd', 'clangd', 'clangd' },
  { 'serve-d', 'serve_d' },
  { 'lua-language-server', 'lua_ls' },
  { 'vtsls', 'vtsls', 'typescript' },
  { 'rust-analyzer', 'rust_analyzer', 'rust' },
}) do
  local binary, server, extra = unpack(s)
  if vim.fn.executable(binary) == 1 then
    servers[server] = { mason = false }
    if extra then
      table.insert(spec, { import = 'lazyvim.plugins.extras.lang.' .. extra })
    end
  end
end
table.insert(spec, { 'neovim/nvim-lspconfig', opts = { servers = servers } })
table.insert(spec, { import = 'plugins' }) -- last, as LazyVim asks

require('lazy').setup({
  spec = spec,
  defaults = { version = false },
  install = { colorscheme = { 'ohmycap', 'habamax' } },
  checker = { enabled = true, notify = false },
})
