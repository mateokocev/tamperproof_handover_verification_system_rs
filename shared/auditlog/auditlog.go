// Code generated - DO NOT EDIT.
// This file is a generated binding and any manual changes will be lost.

package auditlog

import (
	"errors"
	"math/big"
	"strings"

	ethereum "github.com/ethereum/go-ethereum"
	"github.com/ethereum/go-ethereum/accounts/abi"
	"github.com/ethereum/go-ethereum/accounts/abi/bind"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
	"github.com/ethereum/go-ethereum/event"
)

// Reference imports to suppress errors if they are not otherwise used.
var (
	_ = errors.New
	_ = big.NewInt
	_ = strings.NewReader
	_ = ethereum.NotFound
	_ = bind.Bind
	_ = common.Big1
	_ = types.BloomLookup
	_ = event.NewSubscription
	_ = abi.ConvertType
)

// AuditLogMetaData contains all meta data concerning the AuditLog contract.
var AuditLogMetaData = &bind.MetaData{
	ABI: "[{\"type\":\"function\",\"name\":\"get\",\"inputs\":[{\"name\":\"eventHash\",\"type\":\"bytes32\",\"internalType\":\"bytes32\"}],\"outputs\":[{\"name\":\"signer\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"blockNumber\",\"type\":\"uint64\",\"internalType\":\"uint64\"},{\"name\":\"exists\",\"type\":\"bool\",\"internalType\":\"bool\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"record\",\"inputs\":[{\"name\":\"eventHash\",\"type\":\"bytes32\",\"internalType\":\"bytes32\"},{\"name\":\"signer\",\"type\":\"address\",\"internalType\":\"address\"}],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"records\",\"inputs\":[{\"name\":\"\",\"type\":\"bytes32\",\"internalType\":\"bytes32\"}],\"outputs\":[{\"name\":\"signer\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"blockNumber\",\"type\":\"uint64\",\"internalType\":\"uint64\"},{\"name\":\"exists\",\"type\":\"bool\",\"internalType\":\"bool\"}],\"stateMutability\":\"view\"},{\"type\":\"event\",\"name\":\"Recorded\",\"inputs\":[{\"name\":\"eventHash\",\"type\":\"bytes32\",\"indexed\":true,\"internalType\":\"bytes32\"},{\"name\":\"signer\",\"type\":\"address\",\"indexed\":true,\"internalType\":\"address\"},{\"name\":\"blockNumber\",\"type\":\"uint64\",\"indexed\":false,\"internalType\":\"uint64\"}],\"anonymous\":false}]",
}

// AuditLogABI is the input ABI used to generate the binding from.
// Deprecated: Use AuditLogMetaData.ABI instead.
var AuditLogABI = AuditLogMetaData.ABI

// AuditLog is an auto generated Go binding around an Ethereum contract.
type AuditLog struct {
	AuditLogCaller     // Read-only binding to the contract
	AuditLogTransactor // Write-only binding to the contract
	AuditLogFilterer   // Log filterer for contract events
}

// AuditLogCaller is an auto generated read-only Go binding around an Ethereum contract.
type AuditLogCaller struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// AuditLogTransactor is an auto generated write-only Go binding around an Ethereum contract.
type AuditLogTransactor struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// AuditLogFilterer is an auto generated log filtering Go binding around an Ethereum contract events.
type AuditLogFilterer struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// AuditLogSession is an auto generated Go binding around an Ethereum contract,
// with pre-set call and transact options.
type AuditLogSession struct {
	Contract     *AuditLog         // Generic contract binding to set the session for
	CallOpts     bind.CallOpts     // Call options to use throughout this session
	TransactOpts bind.TransactOpts // Transaction auth options to use throughout this session
}

// AuditLogCallerSession is an auto generated read-only Go binding around an Ethereum contract,
// with pre-set call options.
type AuditLogCallerSession struct {
	Contract *AuditLogCaller // Generic contract caller binding to set the session for
	CallOpts bind.CallOpts   // Call options to use throughout this session
}

// AuditLogTransactorSession is an auto generated write-only Go binding around an Ethereum contract,
// with pre-set transact options.
type AuditLogTransactorSession struct {
	Contract     *AuditLogTransactor // Generic contract transactor binding to set the session for
	TransactOpts bind.TransactOpts   // Transaction auth options to use throughout this session
}

// AuditLogRaw is an auto generated low-level Go binding around an Ethereum contract.
type AuditLogRaw struct {
	Contract *AuditLog // Generic contract binding to access the raw methods on
}

// AuditLogCallerRaw is an auto generated low-level read-only Go binding around an Ethereum contract.
type AuditLogCallerRaw struct {
	Contract *AuditLogCaller // Generic read-only contract binding to access the raw methods on
}

// AuditLogTransactorRaw is an auto generated low-level write-only Go binding around an Ethereum contract.
type AuditLogTransactorRaw struct {
	Contract *AuditLogTransactor // Generic write-only contract binding to access the raw methods on
}

// NewAuditLog creates a new instance of AuditLog, bound to a specific deployed contract.
func NewAuditLog(address common.Address, backend bind.ContractBackend) (*AuditLog, error) {
	contract, err := bindAuditLog(address, backend, backend, backend)
	if err != nil {
		return nil, err
	}
	return &AuditLog{AuditLogCaller: AuditLogCaller{contract: contract}, AuditLogTransactor: AuditLogTransactor{contract: contract}, AuditLogFilterer: AuditLogFilterer{contract: contract}}, nil
}

// NewAuditLogCaller creates a new read-only instance of AuditLog, bound to a specific deployed contract.
func NewAuditLogCaller(address common.Address, caller bind.ContractCaller) (*AuditLogCaller, error) {
	contract, err := bindAuditLog(address, caller, nil, nil)
	if err != nil {
		return nil, err
	}
	return &AuditLogCaller{contract: contract}, nil
}

// NewAuditLogTransactor creates a new write-only instance of AuditLog, bound to a specific deployed contract.
func NewAuditLogTransactor(address common.Address, transactor bind.ContractTransactor) (*AuditLogTransactor, error) {
	contract, err := bindAuditLog(address, nil, transactor, nil)
	if err != nil {
		return nil, err
	}
	return &AuditLogTransactor{contract: contract}, nil
}

// NewAuditLogFilterer creates a new log filterer instance of AuditLog, bound to a specific deployed contract.
func NewAuditLogFilterer(address common.Address, filterer bind.ContractFilterer) (*AuditLogFilterer, error) {
	contract, err := bindAuditLog(address, nil, nil, filterer)
	if err != nil {
		return nil, err
	}
	return &AuditLogFilterer{contract: contract}, nil
}

// bindAuditLog binds a generic wrapper to an already deployed contract.
func bindAuditLog(address common.Address, caller bind.ContractCaller, transactor bind.ContractTransactor, filterer bind.ContractFilterer) (*bind.BoundContract, error) {
	parsed, err := AuditLogMetaData.GetAbi()
	if err != nil {
		return nil, err
	}
	return bind.NewBoundContract(address, *parsed, caller, transactor, filterer), nil
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_AuditLog *AuditLogRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _AuditLog.Contract.AuditLogCaller.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_AuditLog *AuditLogRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _AuditLog.Contract.AuditLogTransactor.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_AuditLog *AuditLogRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _AuditLog.Contract.AuditLogTransactor.contract.Transact(opts, method, params...)
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_AuditLog *AuditLogCallerRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _AuditLog.Contract.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_AuditLog *AuditLogTransactorRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _AuditLog.Contract.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_AuditLog *AuditLogTransactorRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _AuditLog.Contract.contract.Transact(opts, method, params...)
}

// Get is a free data retrieval call binding the contract method 0x8eaa6ac0.
//
// Solidity: function get(bytes32 eventHash) view returns(address signer, uint64 blockNumber, bool exists)
func (_AuditLog *AuditLogCaller) Get(opts *bind.CallOpts, eventHash [32]byte) (struct {
	Signer      common.Address
	BlockNumber uint64
	Exists      bool
}, error) {
	var out []interface{}
	err := _AuditLog.contract.Call(opts, &out, "get", eventHash)

	outstruct := new(struct {
		Signer      common.Address
		BlockNumber uint64
		Exists      bool
	})
	if err != nil {
		return *outstruct, err
	}

	outstruct.Signer = *abi.ConvertType(out[0], new(common.Address)).(*common.Address)
	outstruct.BlockNumber = *abi.ConvertType(out[1], new(uint64)).(*uint64)
	outstruct.Exists = *abi.ConvertType(out[2], new(bool)).(*bool)

	return *outstruct, err

}

// Get is a free data retrieval call binding the contract method 0x8eaa6ac0.
//
// Solidity: function get(bytes32 eventHash) view returns(address signer, uint64 blockNumber, bool exists)
func (_AuditLog *AuditLogSession) Get(eventHash [32]byte) (struct {
	Signer      common.Address
	BlockNumber uint64
	Exists      bool
}, error) {
	return _AuditLog.Contract.Get(&_AuditLog.CallOpts, eventHash)
}

// Get is a free data retrieval call binding the contract method 0x8eaa6ac0.
//
// Solidity: function get(bytes32 eventHash) view returns(address signer, uint64 blockNumber, bool exists)
func (_AuditLog *AuditLogCallerSession) Get(eventHash [32]byte) (struct {
	Signer      common.Address
	BlockNumber uint64
	Exists      bool
}, error) {
	return _AuditLog.Contract.Get(&_AuditLog.CallOpts, eventHash)
}

// Records is a free data retrieval call binding the contract method 0x01e64725.
//
// Solidity: function records(bytes32 ) view returns(address signer, uint64 blockNumber, bool exists)
func (_AuditLog *AuditLogCaller) Records(opts *bind.CallOpts, arg0 [32]byte) (struct {
	Signer      common.Address
	BlockNumber uint64
	Exists      bool
}, error) {
	var out []interface{}
	err := _AuditLog.contract.Call(opts, &out, "records", arg0)

	outstruct := new(struct {
		Signer      common.Address
		BlockNumber uint64
		Exists      bool
	})
	if err != nil {
		return *outstruct, err
	}

	outstruct.Signer = *abi.ConvertType(out[0], new(common.Address)).(*common.Address)
	outstruct.BlockNumber = *abi.ConvertType(out[1], new(uint64)).(*uint64)
	outstruct.Exists = *abi.ConvertType(out[2], new(bool)).(*bool)

	return *outstruct, err

}

// Records is a free data retrieval call binding the contract method 0x01e64725.
//
// Solidity: function records(bytes32 ) view returns(address signer, uint64 blockNumber, bool exists)
func (_AuditLog *AuditLogSession) Records(arg0 [32]byte) (struct {
	Signer      common.Address
	BlockNumber uint64
	Exists      bool
}, error) {
	return _AuditLog.Contract.Records(&_AuditLog.CallOpts, arg0)
}

// Records is a free data retrieval call binding the contract method 0x01e64725.
//
// Solidity: function records(bytes32 ) view returns(address signer, uint64 blockNumber, bool exists)
func (_AuditLog *AuditLogCallerSession) Records(arg0 [32]byte) (struct {
	Signer      common.Address
	BlockNumber uint64
	Exists      bool
}, error) {
	return _AuditLog.Contract.Records(&_AuditLog.CallOpts, arg0)
}

// Record is a paid mutator transaction binding the contract method 0x3d840e29.
//
// Solidity: function record(bytes32 eventHash, address signer) returns()
func (_AuditLog *AuditLogTransactor) Record(opts *bind.TransactOpts, eventHash [32]byte, signer common.Address) (*types.Transaction, error) {
	return _AuditLog.contract.Transact(opts, "record", eventHash, signer)
}

// Record is a paid mutator transaction binding the contract method 0x3d840e29.
//
// Solidity: function record(bytes32 eventHash, address signer) returns()
func (_AuditLog *AuditLogSession) Record(eventHash [32]byte, signer common.Address) (*types.Transaction, error) {
	return _AuditLog.Contract.Record(&_AuditLog.TransactOpts, eventHash, signer)
}

// Record is a paid mutator transaction binding the contract method 0x3d840e29.
//
// Solidity: function record(bytes32 eventHash, address signer) returns()
func (_AuditLog *AuditLogTransactorSession) Record(eventHash [32]byte, signer common.Address) (*types.Transaction, error) {
	return _AuditLog.Contract.Record(&_AuditLog.TransactOpts, eventHash, signer)
}

// AuditLogRecordedIterator is returned from FilterRecorded and is used to iterate over the raw logs and unpacked data for Recorded events raised by the AuditLog contract.
type AuditLogRecordedIterator struct {
	Event *AuditLogRecorded // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *AuditLogRecordedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(AuditLogRecorded)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(AuditLogRecorded)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *AuditLogRecordedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *AuditLogRecordedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// AuditLogRecorded represents a Recorded event raised by the AuditLog contract.
type AuditLogRecorded struct {
	EventHash   [32]byte
	Signer      common.Address
	BlockNumber uint64
	Raw         types.Log // Blockchain specific contextual infos
}

// FilterRecorded is a free log retrieval operation binding the contract event 0xcd37cf88417ef8c4683c99716df794fbd8c37f4ed30c194cecd83df22b3135bb.
//
// Solidity: event Recorded(bytes32 indexed eventHash, address indexed signer, uint64 blockNumber)
func (_AuditLog *AuditLogFilterer) FilterRecorded(opts *bind.FilterOpts, eventHash [][32]byte, signer []common.Address) (*AuditLogRecordedIterator, error) {

	var eventHashRule []interface{}
	for _, eventHashItem := range eventHash {
		eventHashRule = append(eventHashRule, eventHashItem)
	}
	var signerRule []interface{}
	for _, signerItem := range signer {
		signerRule = append(signerRule, signerItem)
	}

	logs, sub, err := _AuditLog.contract.FilterLogs(opts, "Recorded", eventHashRule, signerRule)
	if err != nil {
		return nil, err
	}
	return &AuditLogRecordedIterator{contract: _AuditLog.contract, event: "Recorded", logs: logs, sub: sub}, nil
}

// WatchRecorded is a free log subscription operation binding the contract event 0xcd37cf88417ef8c4683c99716df794fbd8c37f4ed30c194cecd83df22b3135bb.
//
// Solidity: event Recorded(bytes32 indexed eventHash, address indexed signer, uint64 blockNumber)
func (_AuditLog *AuditLogFilterer) WatchRecorded(opts *bind.WatchOpts, sink chan<- *AuditLogRecorded, eventHash [][32]byte, signer []common.Address) (event.Subscription, error) {

	var eventHashRule []interface{}
	for _, eventHashItem := range eventHash {
		eventHashRule = append(eventHashRule, eventHashItem)
	}
	var signerRule []interface{}
	for _, signerItem := range signer {
		signerRule = append(signerRule, signerItem)
	}

	logs, sub, err := _AuditLog.contract.WatchLogs(opts, "Recorded", eventHashRule, signerRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(AuditLogRecorded)
				if err := _AuditLog.contract.UnpackLog(event, "Recorded", log); err != nil {
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseRecorded is a log parse operation binding the contract event 0xcd37cf88417ef8c4683c99716df794fbd8c37f4ed30c194cecd83df22b3135bb.
//
// Solidity: event Recorded(bytes32 indexed eventHash, address indexed signer, uint64 blockNumber)
func (_AuditLog *AuditLogFilterer) ParseRecorded(log types.Log) (*AuditLogRecorded, error) {
	event := new(AuditLogRecorded)
	if err := _AuditLog.contract.UnpackLog(event, "Recorded", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}
