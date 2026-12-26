-- Written by ohmycap. Put your own plugins in another file of this folder.
return {
  -- colors/ohmycap.lua follows the theme.
  { 'LazyVim/LazyVim', opts = { colorscheme = 'ohmycap' } },
  -- Added to LazyVim's own list, also for languages without a server here.
  { 'nvim-treesitter/nvim-treesitter',
    opts = { ensure_installed = { 'cpp', 'd', 'go', 'java', 'rust' } } },
  -- LazyVim's command loads a lombok.jar that only Mason's jdtls has.
  { 'mfussenegger/nvim-jdtls', optional = true, opts = { cmd = { 'jdtls' } } },
}
