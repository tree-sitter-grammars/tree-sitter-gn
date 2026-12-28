import XCTest
import SwiftTreeSitter
import TreeSitterGN

final class TreeSitterGNTests: XCTestCase {
    func testCanLoadGrammar() throws {
        let parser = Parser()
        let language = Language(language: tree_sitter_gn())
        XCTAssertNoThrow(try parser.setLanguage(language),
                         "Error loading GN (Generate Ninja) grammar")
    }
}
