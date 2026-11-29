# testdata

Мини-дерево для локального прогона без настоящего Telegram:

```
testdata/tdata/
  key_datas
  settings
  0123456789abcdef/
    key_datas
    configs/config
    user_data/cache.bin   (70 КиБ, должен отброситься light-фильтром)
```

Прогон:

```
./krisa -local -workdir testdata/tdata
unzip -l krisa-*.zip
```

Ожидается: `tdata/key_datas`, `tdata/settings`, каталог аккаунта с
`key_datas` и `configs`, без `user_data/cache.bin`.
