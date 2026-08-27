# Pierwsza wtyczka Arka

1. Zaimplementuj `PluginService`, używając wygenerowanych bindingów Go lub Rust.
2. Każdy stan wiąż z `plugin_instance_id`. Ta sama paczka może mieć wiele
   niezależnych konfiguracji i być użyta wielokrotnie.
3. Opisz konfigurację ścisłym schematem JSON. Hasła zapisuj wyłącznie jako
   uchwyty do sekretów, nigdy jako wartości w JSON.
4. Uruchom harness zgodności z dwiema instancjami tej samej paczki. Wykrywa to
   przypadkowy globalny/singletonowy stan.
5. Zbuduj deterministyczny artefakt dla każdej platformy i zadeklaruj minimalne
   capabilities.
6. Wyślij paczkę do podpisania w rejestrze. Lokalny tryb deweloperski wymaga
   jawnie przypiętego digestu i nie może zostać włączony zdalną polityką.

Protokół znajduje się w `proto/cydefen/arka/plugin/v1/plugin.proto`. Plików
wygenerowanych nie edytujemy ręcznie; zarządza nimi generator suite.
