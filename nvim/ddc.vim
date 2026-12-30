call pum#set_option(#{
    \   auto_confirm_time: 1500,
    \   max_width: 80,
    \   use_setline: v:true,
    \ })

" 日本語は漢字とカタカナのまとまりを候補にし、前後の助詞を含めない。
let s:word = '[一-龯々]+[ァ-ヶー]*|[ァ-ヶー]+|[a-zA-Z0-9_]+'

call ddc#custom#patch_global(#{
    \     ui: 'pum',
    \     autoCompleteEvents: [
    \         'InsertEnter',
    \         'TextChangedI',
    \         'TextChangedP',
    \     ],
    \     sources: [
    \         'around',
    \         'buffer',
    \         'file',
    \         'rg',
    \     ],
    \     sourceOptions: #{
    \         _: #{
    \             ignoreCase: v:true,
    \             matchers: [
    \                 'matcher_head',
    \                 'matcher_length'
    \             ],
    \             sorters: [
    \                 'sorter_rank'
    \             ],
    \             converters: [
    \                 'converter_remove_overlap',
    \                 'converter_truncate_abbr',
    \             ],
    \             timeout: 1000,
    \         },
    \         around: #{
    \             mark: 'around',
    \             keywordPattern: s:word,
    \             minAutoCompleteLength: 2,
    \         },
    \         buffer: #{
    \             mark: 'buffer',
    \             keywordPattern: s:word,
    \             minAutoCompleteLength: 2,
    \         },
    \         file: #{
    \             mark: 'file',
    \             isVolatile: v:true,
    \             minAutoCompleteLength: 1000,
    \             forceCompletionPattern: '\S/\S*',
    \         },
    \         rg: #{
    \             mark: 'rg',
    \             minAutoCompleteLength: 5,
    \             enabledIf: "finddir('.git', ';') != '' || findfile('.git', ';') != ''",
    \         },
    \     },
    \     sourceParams: #{
    \         buffer: #{
    \             requireSameFiletype: v:false,
    \             limitBytes: 50000,
    \         },
    \         file: #{
    \             filenameChars: '[:keyword:].',
    \         },
    \     },
    \     postFilters: [
    \         'sorter_head',
    \     ],
    \ })

" Keymap for insert mode
inoremap <expr> <TAB>
    \ pum#visible() ? '<Cmd>call pum#map#insert_relative(+1)<CR>' :
    \ (col('.') <= 1 <Bar><Bar> getline('.')[col('.') - 2] =~# '\s') ?
    \ '<TAB>' : ddc#map#manual_complete()
inoremap <C-n>   <Cmd>call pum#map#select_relative(+1)<CR>
inoremap <C-p>   <Cmd>call pum#map#select_relative(-1)<CR>
inoremap <expr> j
    \ pum#entered() ?
    \ '<Cmd>call pum#map#insert_relative(+1)<CR>' : 'j'
inoremap <expr> k
    \ pum#entered() ?
    \ '<Cmd>call pum#map#insert_relative(-1)<CR>' : 'k'
inoremap <expr> q
    \ ddc#visible() ?
    \ '<Cmd>call ddc#hide()<CR>' : 'q'

call ddc#enable()
