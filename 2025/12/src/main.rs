use std::fs;
use std::env;

fn main() {
    let args: Vec<String> = env::args().collect();
    let file_path: &str = if args.len() > 1 { &args[1] } else { "test.txt" };
    let nodes: Vec<Node> = load(file_path);
}

struct Node {
    links: Vec<Link>
}

struct Link {
    id: u32,
    score: u32
}

struct Path {
    score: u32,
    nodes: Vec<u32>
}

fn parse_link(text: &str) -> Link {
    let mut iter = text.split(':');
    return Link {
        id: iter.next().unwrap().parse().unwrap(),
        score: iter.next().unwrap().parse().unwrap()
    }
}

fn parse_node(text: &str) -> Node {
    return Node {
        links: text.split(",").map(|link| parse_link(link)).collect()
    }
}

fn load(file_path: &str) -> Vec<Node> {
    return fs::read_to_string(file_path)
        .unwrap()
        .lines()
        .map(|line| parse_node(line))
        .collect::<Vec<Node>>();
}

// fn evaluate(nodes: Vec<Node>) -> Path {
//     panic();
// }