// SPDX-License-Identifier: MIT
pragma solidity ^0.8.28;

contract AuditLog {
    struct Record {
        address signer;
        uint64 blockNumber;
        bool exists;
    }

    mapping(bytes32 => Record) public records;

    event Recorded(bytes32 indexed eventHash, address indexed signer, uint64 blockNumber);

    function record(bytes32 eventHash, address signer) external {
        require(!records[eventHash].exists, "already recorded");
        records[eventHash] = Record(signer, uint64(block.number), true);
        emit Recorded(eventHash, signer, uint64(block.number));
    }

    function get(bytes32 eventHash) external view returns (address signer, uint64 blockNumber, bool exists) {
        Record memory r = records[eventHash];
        return (r.signer, r.blockNumber, r.exists);
    }
}
