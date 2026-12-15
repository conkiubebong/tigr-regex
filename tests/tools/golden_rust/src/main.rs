// Differential tooling against the Rust regex crate (MIT OR Apache-2.0).
//   golden_rust mkcorpus <regex-repo>/testdata   writes hex(pattern) TAB hex(input) lines
//   golden_rust run <cases-file>                  writes the matches of regex::bytes, same format as tests/tools/golden_go
use regex::bytes::Regex as BRegex;
use regex::Regex as SRegex;
use std::collections::HashMap;
use std::io::{BufRead, BufWriter, Write};

fn hex(b: &[u8]) -> String {
    let mut s = String::with_capacity(b.len() * 2);
    for x in b {
        s.push_str(&format!("{:02x}", x));
    }
    s
}

fn unhex(s: &str) -> Vec<u8> {
    (0..s.len() / 2).map(|i| u8::from_str_radix(&s[2 * i..2 * i + 2], 16).unwrap()).collect()
}

fn value_bytes(v: &toml::Value) -> Option<Vec<u8>> {
    match v {
        toml::Value::String(s) => Some(s.as_bytes().to_vec()),
        toml::Value::Array(a) => {
            let mut out = Vec::new();
            for x in a {
                out.push(x.as_integer()? as u8);
            }
            Some(out)
        }
        _ => None,
    }
}

fn mkcorpus(dir: &str) {
    let out = std::io::stdout();
    let mut w = BufWriter::new(out.lock());
    let mut seen = std::collections::HashSet::new();
    let mut files = Vec::new();
    for d in [dir.to_string(), format!("{}/fowler", dir)] {
        for e in std::fs::read_dir(&d).unwrap() {
            let p = e.unwrap().path();
            if p.extension().map(|x| x == "toml").unwrap_or(false) {
                files.push(p);
            }
        }
    }
    files.sort();
    for p in files {
        let text = std::fs::read_to_string(&p).unwrap();
        let v: toml::Value = text.parse().unwrap();
        let tests = match v.get("test").and_then(|t| t.as_array()) {
            Some(t) => t.clone(),
            None => continue,
        };
        for t in tests {
            let re = match t.get("regex") {
                Some(toml::Value::String(s)) => s.clone(),
                _ => continue,
            };
            let hay = match t.get("haystack").and_then(value_bytes) {
                Some(h) => h,
                None => continue,
            };
            // Only default options: the corpus feeds the default compile of every engine.
            let mut skip = false;
            for k in ["unicode", "utf8", "case-insensitive", "match-kind", "search-kind", "bounds", "anchored", "line-terminator", "unescape"] {
                if let Some(x) = t.get(k) {
                    if k == "unicode" && x.as_bool() == Some(true) { continue; }
                    if k == "utf8" && x.as_bool() == Some(true) { continue; }
                    if k == "match-kind" && x.as_str() == Some("leftmost-first") { continue; }
                    if k == "search-kind" && x.as_str() == Some("leftmost") { continue; }
                    skip = true;
                }
            }
            if skip { continue; }
            let key = format!("{}\t{}", hex(re.as_bytes()), hex(&hay));
            if seen.insert(key.clone()) {
                writeln!(w, "{}", key).unwrap();
            }
        }
    }
}

fn run(path: &str) {
    let f = std::fs::File::open(path).unwrap();
    let out = std::io::stdout();
    let mut w = BufWriter::new(out.lock());
    let mut cache: HashMap<String, Option<(SRegex, BRegex)>> = HashMap::new();
    for line in std::io::BufReader::new(f).lines() {
        let line = line.unwrap();
        let mut it = line.split('\t');
        let ph = it.next().unwrap().to_string();
        let ih = it.next().unwrap_or("");
        let hay = unhex(ih);
        if !cache.contains_key(&ph) {
            if cache.len() > 64 { cache.clear(); }
            let pb = unhex(&ph);
            let re = match std::str::from_utf8(&pb) {
                Ok(s) => match (SRegex::new(s), BRegex::new(s)) {
                    (Ok(a), Ok(b)) => Some((a, b)),
                    _ => None,
                },
                Err(_) => None,
            };
            cache.insert(ph.clone(), re);
        }
        match cache.get(&ph).unwrap() {
            None => writeln!(w, "E").unwrap(),
            Some((sre, bre)) => {
                let mut parts: Vec<String> = Vec::new();
                // valid UTF-8 input uses the &str API (empty matches never split a code point);
                // other input uses regex::bytes
                if let Ok(hs) = std::str::from_utf8(&hay) {
                    for caps in sre.captures_iter(hs) {
                        let mut xs: Vec<String> = Vec::new();
                        for i in 0..caps.len() {
                            match caps.get(i) {
                                Some(m) => { xs.push(m.start().to_string()); xs.push(m.end().to_string()); }
                                None => { xs.push("-1".to_string()); xs.push("-1".to_string()); }
                            }
                        }
                        parts.push(xs.join(","));
                    }
                } else {
                    for caps in bre.captures_iter(&hay) {
                        let mut xs: Vec<String> = Vec::new();
                        for i in 0..caps.len() {
                            match caps.get(i) {
                                Some(m) => { xs.push(m.start().to_string()); xs.push(m.end().to_string()); }
                                None => { xs.push("-1".to_string()); xs.push("-1".to_string()); }
                            }
                        }
                        parts.push(xs.join(","));
                    }
                }
                writeln!(w, "{}", parts.join(";")).unwrap();
            }
        }
    }
}
fn make_text(n: usize) -> Vec<u8> {
    let words = ["the", "quick", "brown", "fox", "jumps", "over", "lazy", "dog", "Sherlock", "Holmes", "walking", "talking", "regular", "expression", "engine", "Watson", "street", "London", "noise", "of", "and", "in", "a"];
    let mut out: Vec<u8> = Vec::new();
    let mut seed: u64 = 12345;
    while out.len() < n {
        seed = (seed * 1103515245 + 12345) % 2147483648;
        out.extend_from_slice(words[((seed / 65536) % words.len() as u64) as usize].as_bytes());
        if (seed / 4096) % 17 == 0 { out.extend_from_slice(b".\n"); } else { out.push(b' '); }
    }
    out
}

fn bench1(name: &str, pat: &str, text: &[u8], count: bool) {
    let re = BRegex::new(pat).unwrap();
    let start = std::time::Instant::now();
    let (mut iters, mut cnt) = (0u64, 0usize);
    while start.elapsed().as_millis() < 1500 {
        if count { cnt = re.captures_iter(text).count(); } else if re.is_match(text) { cnt = 1; }
        iters += 1;
    }
    let el = start.elapsed().as_secs_f64();
    println!("{}: {:.1} MB/s ({} matches)   {}", name, text.len() as f64 * iters as f64 / 1e6 / el, cnt, pat);
}

fn bench() {
    let text = make_text(2000000);
    bench1("literal absent       ", "zzzqqq", &text, false);
    bench1("literal rare         ", "Watson street London noise of", &text, false);
    bench1("class run absent     ", "[0-9]{4}-[0-9]{2}", &text, false);
    bench1("literal count        ", "Holmes", &text, true);
    bench1("alternation          ", "Sherlock|Watson|London", &text, true);
    bench1("word + suffix        ", "[a-z]+ing", &text, true);
    bench1("captures             ", r"(?-u)(\w+) (\w+)\.", &text, true);
    bench1("word boundary        ", r"(?-u)\bfox\b", &text, true);
    bench1("case insensitive     ", "(?i)sherlock holmes", &text, true);
    bench1("unicode class        ", r"\p{Lu}\p{Ll}+", &text, true);
    bench1("any run + literal    ", ".*Holmes", &text, true);
    let xs = vec![b'x'; 200000];
    bench1("pathological (x+x+)+y", "(x+x+)+y", &xs, false);
    let ys = vec![b'a'; 20000];
    bench1("pathological (a*)*b  ", "(a*)*b", &ys, false);
}

fn main() {
    let a: Vec<String> = std::env::args().collect();
    match a[1].as_str() {
        "mkcorpus" => mkcorpus(&a[2]),
        "run" => run(&a[2]),
        "bench" => bench(),
        _ => panic!("usage"),
    }
}