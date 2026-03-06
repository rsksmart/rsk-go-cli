// SPDX-License-Identifier: MIT
pragma solidity ^0.8.19;

import "@openzeppelin/contracts/access/Ownable.sol";

contract VotingWithZK is Ownable {
    struct Vote {
        uint256 proposalId;
        bytes32 nullifierHash;
        bool hasVoted;
    }

    mapping(bytes32 => Vote) public votes;
    mapping(uint256 => uint256) public proposalVotes;

    event VoteCast(uint256 indexed proposalId, bytes32 nullifierHash);

    constructor() Ownable(msg.sender) {}

    function castVote(
        uint256 proposalId,
        bytes32 nullifierHash,
        bytes32 proof // Simplified - in real implementation, verify ZK proof
    ) external {
        require(!votes[nullifierHash].hasVoted, "Already voted");

        votes[nullifierHash] = Vote({
            proposalId: proposalId,
            nullifierHash: nullifierHash,
            hasVoted: true
        });

        proposalVotes[proposalId]++;

        emit VoteCast(proposalId, nullifierHash);
    }

    function getProposalVotes(uint256 proposalId) external view returns (uint256) {
        return proposalVotes[proposalId];
    }

    function hasVoted(bytes32 nullifierHash) external view returns (bool) {
        return votes[nullifierHash].hasVoted;
    }
}