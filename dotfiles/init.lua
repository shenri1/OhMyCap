-- Written by ohmycap, Dotfiles page. Small on purpose.

vim.g.mapleader = ' '
vim.g.maplocalleader = ' '

local o = vim.o
o.number = true
o.relativenumber = true
o.signcolumn = 'yes'
o.cursorline = true
o.scrolloff = 6
o.splitright = true
o.splitbelow = true
o.ignorecase = true
o.smartcase = true
o.expandtab = true
o.shiftwidth = 4
o.tabstop = 4
o.undofile = true
o.clipboard = 'unnamedplus'
o.completeopt = 'menuone,noselect,popup'

pcall(vim.cmd.colorscheme, 'ohmycap') -- colors/ohmycap.lua follows the theme

-- Neovim already maps K, grn, gra, grr, gri, [d and ]d.
vim.keymap.set('n', '<Esc>', '<cmd>nohlsearch<cr>')
vim.keymap.set('n', '<leader>w', '<cmd>write<cr>', { desc = 'Save' })
vim.keymap.set('n', '<leader>q', '<cmd>quit<cr>', { desc = 'Quit' })
vim.keymap.set('n', '<leader>e', '<cmd>Explore<cr>', { desc = 'Files' })
vim.keymap.set('n', '<leader>d', vim.diagnostic.open_float, { desc = 'Diagnostic' })
vim.keymap.set('n', '<leader>f', vim.lsp.buf.format, { desc = 'Format' })

vim.diagnostic.config({ virtual_text = true })

-- Language servers come from the system; only the installed ones start.
local servers = {
  basedpyright = { cmd = { 'basedpyright-langserver', '--stdio' }, filetypes = { 'python' },
    root_markers = { 'pyproject.toml', 'pyrightconfig.json', '.git' } },
  ruff = { cmd = { 'ruff', 'server' }, filetypes = { 'python' },
    root_markers = { 'pyproject.toml', 'ruff.toml', '.git' } },
  jdtls = { cmd = { 'jdtls' }, filetypes = { 'java' },
    root_markers = { 'pom.xml', 'build.gradle', '.git' } },
  gopls = { cmd = { 'gopls' }, filetypes = { 'go', 'gomod' }, root_markers = { 'go.work', 'go.mod', '.git' } },
  clangd = { cmd = { 'clangd' }, filetypes = { 'c', 'cpp' },
    root_markers = { 'compile_commands.json', '.clangd', '.git' } },
  serve_d = { cmd = { 'serve-d' }, filetypes = { 'd' }, root_markers = { 'dub.json', 'dub.sdl', '.git' } },
  vtsls = { cmd = { 'vtsls', '--stdio' },
    filetypes = { 'javascript', 'javascriptreact', 'typescript', 'typescriptreact' },
    root_markers = { 'tsconfig.json', 'package.json', '.git' } },
  rust_analyzer = { cmd = { 'rust-analyzer' }, filetypes = { 'rust' }, root_markers = { 'Cargo.toml', '.git' } },
}
for name, config in pairs(servers) do
  if vim.fn.executable(config.cmd[1]) == 1 then
    vim.lsp.config(name, config)
    vim.lsp.enable(name)
  end
end

-- Native completion, as you type.
vim.api.nvim_create_autocmd('LspAttach', {
  callback = function(event)
    vim.lsp.completion.enable(true, event.data.client_id, event.buf, { autotrigger = true })
  end,
})

-- Tree-sitter. The first start downloads the plugin; without network, Neovim
-- starts anyway and tries again next time.
vim.api.nvim_create_autocmd('PackChanged', {
  callback = function(event)
    if event.data.spec.name == 'nvim-treesitter' and event.data.kind == 'update' then
      vim.cmd.packadd('nvim-treesitter')
      vim.cmd('TSUpdate')
    end
  end,
})
pcall(vim.pack.add, {
  { src = 'https://github.com/nvim-treesitter/nvim-treesitter', version = 'main' },
}, { confirm = false })

local ok, treesitter = pcall(require, 'nvim-treesitter')
-- Building a parser needs tree-sitter-cli, from the Languages page.
if ok and vim.fn.executable('tree-sitter') == 1 then
  treesitter.install({ 'python', 'java', 'go', 'c', 'cpp', 'd', 'javascript', 'typescript', 'tsx',
    'rust', 'bash', 'json', 'yaml', 'toml' })
end

vim.api.nvim_create_autocmd('FileType', {
  callback = function(event)
    pcall(vim.treesitter.start, event.buf) -- fails where there is no parser
  end,
})
